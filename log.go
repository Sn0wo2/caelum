package caelum

import (
	"context"
	"fmt"
	"slices"
	"unicode/utf8"
	"unsafe"
)

func (l *Logger) Log(level Level, message string, fields ...Field) error {
	return l.LogContext(context.Background(), level, message, fields...)
}

func (l *Logger) LogContext(ctx context.Context, level Level, message string, fields ...Field) error {
	_, err := l.logContext(ctx, level, message, fields...)

	return err
}

func (l *Logger) Error(message string, fields ...Field) error {
	return l.Log(LevelError, message, fields...)
}

func (l *Logger) Warn(message string, fields ...Field) error {
	return l.Log(LevelWarn, message, fields...)
}

func (l *Logger) Info(message string, fields ...Field) error {
	return l.Log(LevelInfo, message, fields...)
}

func (l *Logger) Debug(message string, fields ...Field) error {
	return l.Log(LevelDebug, message, fields...)
}

func (l *Logger) Trace(message string, fields ...Field) error {
	return l.Log(LevelTrace, message, fields...)
}

func (l *Logger) Event(value Event) error {
	_, err := l.event(value)

	return err
}

func (l *Logger) SetFilter(filter string) error {
	return l.call(nil, "set filter", func() int32 {
		return l.api.SetFilter(l.handle, unsafe.StringData(filter), uintptr(len(filter)))
	})
}

func (l *Logger) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	accepted, err := l.logContext(context.Background(), LevelInfo, string(p))
	if accepted {
		return len(p), err
	}

	return 0, err
}

func (l *Logger) logContext(ctx context.Context, level Level, message string, fields ...Field) (bool, error) {
	var code uint32

	switch level {
	case LevelError:
		code = 0
	case LevelWarn:
		code = 1
	case LevelInfo:
		code = 2
	case LevelDebug:
		code = 3
	case LevelTrace:
		code = 4
	default:
		return false, fmt.Errorf("%w: invalid log level %q", ErrInvalidArgument, level)
	}

	var eventFields map[string]any
	if len(fields) != 0 {
		eventFields = make(map[string]any, len(fields))
		for _, field := range fields {
			eventFields[field.Key] = field.Value
		}
	}

	value := withParent(ctx, Event{Level: level, Message: message, Fields: eventFields})
	if len(fields) != 0 || !l.disableCaller || value.Parent != nil ||
		l.stacktrace == nil && level == LevelError ||
		slices.Contains(l.stacktrace, level) || !utf8.ValidString(message) {
		return l.event(value)
	}

	return l.emit(nil, "log", func() int32 {
		return l.api.Log(l.handle, code, unsafe.StringData(message), uintptr(len(message)))
	})
}

func (l *Logger) event(value Event) (bool, error) {
	if err := value.Parent.check(l); err != nil {
		return false, err
	}

	value = l.capture(value, l.stacktrace)

	encoded, err := marshalEvent(value)
	if err != nil {
		return false, fmt.Errorf("%w: encode event: %w", ErrInvalidArgument, err)
	}

	return l.emit(value.Parent, "event", func() int32 {
		return l.api.Event(l.handle, encoded, uintptr(len(encoded)))
	})
}
