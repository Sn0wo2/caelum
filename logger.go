package caelum

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"

	"github.com/Sn0wo2/caelum/internal/native"
)

type Logger struct {
	mu      sync.Mutex
	api     *native.API
	handle  uint64
	writer  io.Writer
	buffer  []byte
	pending []byte
	pumping bool
	closing bool
	closed  bool

	disableCaller bool
	callerSkip    int
	stacktrace    []Level
	asyncOutput   bool
}

func New(cfg Config) (*Logger, error) {
	if cfg.CallerSkip < 0 {
		return nil, fmt.Errorf("%w: caller skip cannot be negative", ErrInvalidArgument)
	}

	if cfg.Capacity < 0 {
		return nil, fmt.Errorf("%w: capacity cannot be negative", ErrInvalidArgument)
	}

	for _, level := range cfg.Stacktrace {
		if !level.Valid() {
			return nil, fmt.Errorf("%w: invalid stacktrace level %q", ErrInvalidArgument, level)
		}
	}

	nativeConfig := cfg.NativeConfig
	stdout := os.Stdout

	if nativeConfig == nil {
		cfg.Writers = slices.Clone(cfg.Writers)
		if cfg.Writers == nil {
			cfg.Writers = []Writer{DefaultWriter()}
		}

		outputFile, _ := cfg.Writer.(*os.File)
		autoColor := (cfg.Writer == nil || outputFile == stdout) &&
			os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"

		var depth ColorDepth

		for i := range cfg.Writers {
			writer := &cfg.Writers[i]
			if writer.Stacktrace == nil {
				writer.Stacktrace = []Level{}
			}

			if autoColor && (writer.Target == "" || writer.Target == WriterTargetBuffered) &&
				writer.Format != FormatJSON && writer.ColorDepth == "" &&
				(writer.Compact == nil || writer.Compact.ColorDepth == "") {
				if depth == "" {
					depth = ColorDepthNoColor
					if stdout != nil && terminalSupportsColor(stdout.Fd()) {
						depth = ColorDepthANSI16
					}
				}

				writer.ColorDepth = depth
			}
		}

		var err error
		if nativeConfig, err = json.Marshal(cfg); err != nil {
			return nil, fmt.Errorf("%w: encode native config: %w", ErrInvalidArgument, err)
		}
	} else if !json.Valid(nativeConfig) {
		return nil, fmt.Errorf("%w: native config is not valid JSON", ErrInvalidArgument)
	}

	buffered, asyncOutput := inspectOutputs(nativeConfig)
	if cfg.Writer != nil && !buffered {
		return nil, fmt.Errorf("%w: Go writer requires a buffered writer target", ErrInvalidArgument)
	}

	api, err := native.Load(cfg.Loader)
	if err != nil {
		return nil, err
	}

	var handle uint64

	if err := callNative(api, "create", func() int32 {
		return api.Create(nativeConfig, uintptr(len(nativeConfig)), uintptr(cmp.Or(cfg.Capacity, 4<<20)), &handle)
	}); err != nil {
		return nil, err
	}

	return &Logger{
		api:           api,
		handle:        handle,
		writer:        cmp.Or(cfg.Writer, io.Writer(stdout)),
		buffer:        make([]byte, 32*1024),
		disableCaller: cfg.DisableCaller,
		callerSkip:    cfg.CallerSkip,
		stacktrace:    slices.Clone(cfg.Stacktrace),
		asyncOutput:   asyncOutput,
	}, nil
}

func (l *Logger) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()

		return nil
	}

	if l.closing || l.pumping {
		l.mu.Unlock()

		return ErrBusy
	}

	l.closing = true
	l.mu.Unlock()

	defer func() {
		l.mu.Lock()
		l.closing = false
		l.mu.Unlock()
	}()

	owned, err := l.pump(true)
	if err != nil {
		return err
	}

	if !owned {
		return ErrBusy
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.pumping {
		return ErrBusy
	}

	if err := callNative(l.api, "destroy", func() int32 { return l.api.Destroy(l.handle) }); err != nil {
		return err
	}

	l.closed = true
	l.pending = nil
	l.buffer = nil

	return nil
}

func (l *Logger) begin() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()

		return ErrClosed
	}

	if l.closing {
		l.mu.Unlock()

		return ErrBusy
	}

	return nil
}

func (l *Logger) call(span *Span, operation string, invoke func() int32) error {
	if err := span.lock(l); err != nil {
		return err
	}
	defer span.unlock()

	if err := l.begin(); err != nil {
		return err
	}
	defer l.mu.Unlock()

	return callNative(l.api, operation, invoke)
}

func (l *Logger) emit(span *Span, operation string, invoke func() int32) (bool, error) {
	if err := l.call(span, operation, invoke); err != nil {
		return false, err
	}

	_, err := l.pump(false)

	return true, err
}
