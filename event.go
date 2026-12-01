package caelum

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/url"
	"runtime"
	"slices"
	"strings"
)

type Event struct {
	Level      Level          `json:"level,omitempty"`
	Message    string         `json:"message"`
	Target     string         `json:"target,omitempty"`
	Name       string         `json:"name,omitempty"`
	ModulePath string         `json:"module_path,omitempty"`
	File       string         `json:"file,omitempty"`
	Line       int            `json:"line,omitempty"`
	Fields     map[string]any `json:"fields,omitempty"`
	Parent     *Span          `json:"-"`
}

type eventJSON Event

func (value Event) MarshalJSON() ([]byte, error) {
	if err := value.Parent.check(nil); err != nil {
		return nil, err
	}

	return marshalEvent(value)
}

func (value *Event) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf("%w: event must be an object", ErrInvalidArgument)
	}

	var fields struct {
		eventJSON
		Parent json.RawMessage `json:"parent"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}

	if len(fields.Parent) != 0 && !bytes.Equal(bytes.TrimSpace(fields.Parent), []byte("null")) {
		return fmt.Errorf("%w: parent span IDs cannot be decoded; set Event.Parent to a Span or use context propagation", ErrInvalidArgument)
	}

	if fields.Line < 0 || uint64(fields.Line) > math.MaxUint32 {
		return fmt.Errorf("%w: event line must fit in uint32", ErrInvalidArgument)
	}

	*value = Event(fields.eventJSON)

	return nil
}

func marshalEvent(value Event) ([]byte, error) {
	if value.Line < 0 || uint64(value.Line) > math.MaxUint32 {
		return nil, fmt.Errorf("%w: event line must fit in uint32", ErrInvalidArgument)
	}

	value.Fields = normalizeFields(value.Fields)

	return json.Marshal(struct {
		eventJSON
		Parent SpanID `json:"parent,omitempty"`
	}{eventJSON: eventJSON(value), Parent: value.Parent.ID()})
}

func (l *Logger) capture(event Event, stacktrace []Level) Event {
	needCaller := !l.disableCaller && (event.Target == "" || event.ModulePath == "" || event.File == "" || event.Line == 0)
	level := cmp.Or(event.Level, LevelInfo)

	needStack := stacktrace == nil && level == LevelError || slices.Contains(stacktrace, level)
	if !needCaller && !needStack {
		return event
	}

	var (
		pcs   [128]uintptr
		stack []string
	)

	depth := 64
	if needStack {
		depth = len(pcs)
	}

	n := runtime.Callers(2, pcs[:depth])
	if needStack {
		stack = make([]string, 0, n)
	}

	skip := l.callerSkip
	frames := runtime.CallersFrames(pcs[:n])

	for more := true; more; {
		var frame runtime.Frame

		frame, more = frames.Next()
		if strings.HasPrefix(frame.Function, "runtime.") || strings.HasPrefix(frame.Function, modulePath+".") {
			continue
		}

		if skip > 0 {
			skip--

			continue
		}

		if needCaller {
			needCaller = false

			pkg := frame.Function
			start := strings.LastIndexByte(pkg, '/') + 1

			if dot := strings.IndexByte(pkg[start:], '.'); dot >= 0 {
				pkg = pkg[:start+dot]
			}

			if unescaped, err := url.PathUnescape(pkg); err == nil {
				pkg = unescaped
			}

			event.Target = cmp.Or(event.Target, pkg)
			event.ModulePath = cmp.Or(event.ModulePath, pkg)
			event.File = cmp.Or(event.File, frame.File)
			event.Line = cmp.Or(event.Line, frame.Line)
		}

		if !needStack {
			break
		}

		stack = append(stack, fmt.Sprintf("%s (%s:%d)", frame.Function, frame.File, frame.Line))
	}

	if len(stack) == 0 {
		return event
	}

	name := "stacktrace"
	for suffix := 1; ; suffix++ {
		if _, exists := event.Fields[name]; !exists {
			break
		}

		name = fmt.Sprintf("go_stacktrace_%d", suffix)
	}

	fields := make(map[string]any, len(event.Fields)+1)
	maps.Copy(fields, event.Fields)

	fields[name] = stack
	event.Fields = fields

	return event
}
