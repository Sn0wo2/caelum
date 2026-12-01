package caelum

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Sn0wo2/caelum/internal/native"
)

func (l *Logger) Dropped() (uint64, error) {
	var (
		written uintptr
		dropped uint64
	)

	if err := l.call(nil, "dropped", func() int32 {
		return l.api.Drain(l.handle, nil, 0, &written, &dropped)
	}); err != nil {
		return 0, err
	}

	return dropped, nil
}

func (l *Logger) Flush() error {
	if err := l.begin(); err != nil {
		return err
	}
	l.mu.Unlock()

	owned, err := l.pump(true)
	if err != nil {
		return err
	}

	if !owned {
		return ErrBusy
	}

	if l.asyncOutput {
		return fmt.Errorf("caelum: native file/async outputs require Close; acta ABI %d cannot flush them: %w", native.ABIVersion, errors.ErrUnsupported)
	}

	return nil
}

func inspectOutputs(data []byte) (buffered, async bool) {
	var cfg struct {
		Writers []struct {
			Target any `json:"target"`
		} `json:"writers"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil || cfg.Writers == nil {
		return true, false
	}

	for _, writer := range cfg.Writers {
		switch target := writer.Target.(type) {
		case string:
			buffered = buffered || WriterTarget(target) == WriterTargetBuffered
		case map[string]any:
			_, bufferedVariant := target["buffered"]
			_, file := target["file"]
			_, stdout := target["asyncstdout"]
			_, stderr := target["asyncstderr"]
			buffered = buffered || bufferedVariant
			async = async || file || stdout || stderr
		}
	}

	return buffered, async
}

func (l *Logger) drain() error {
	var (
		written uintptr
		dropped uint64
	)

	if err := callNative(l.api, "drain", func() int32 {
		return l.api.Drain(l.handle, l.buffer, uintptr(len(l.buffer)), &written, &dropped)
	}); err != nil {
		return err
	}

	if written > uintptr(len(l.buffer)) {
		return fmt.Errorf("caelum: drain returned invalid byte count %d", written)
	}

	l.pending = l.buffer[:written]

	return nil
}

func (l *Logger) pump(flush bool) (bool, error) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()

		return false, ErrClosed
	}

	if l.pumping {
		l.mu.Unlock()

		return false, nil
	}

	l.pumping = true

	defer func() {
		l.pumping = false
		l.mu.Unlock()
	}()

	for {
		if len(l.pending) == 0 {
			if err := l.drain(); err != nil || len(l.pending) == 0 && !flush {
				return true, err
			}

			if len(l.pending) == 0 {
				l.mu.Unlock()

				err := func() error {
					defer l.mu.Lock()

					if flusher, ok := l.writer.(interface{ Flush() error }); ok {
						return flusher.Flush()
					}

					return nil
				}()
				if err != nil {
					return true, err
				}

				if err := l.drain(); err != nil || len(l.pending) == 0 {
					return true, err
				}
			}
		}

		chunk := l.pending
		l.mu.Unlock()

		written, err := func() (int, error) {
			defer l.mu.Lock()

			return l.writer.Write(chunk)
		}()
		if written < 0 || written > len(chunk) {
			err = fmt.Errorf("caelum: invalid write count %d", written)
			written = 0
		} else if err == nil && written != len(chunk) {
			err = io.ErrShortWrite
		}

		l.pending = l.pending[written:]

		if err != nil {
			return true, err
		}
	}
}
