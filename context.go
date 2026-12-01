package caelum

import "context"

func (l *Logger) ErrorContext(ctx context.Context, message string, fields ...Field) error {
	return l.LogContext(ctx, LevelError, message, fields...)
}

func (l *Logger) WarnContext(ctx context.Context, message string, fields ...Field) error {
	return l.LogContext(ctx, LevelWarn, message, fields...)
}

func (l *Logger) InfoContext(ctx context.Context, message string, fields ...Field) error {
	return l.LogContext(ctx, LevelInfo, message, fields...)
}

func (l *Logger) DebugContext(ctx context.Context, message string, fields ...Field) error {
	return l.LogContext(ctx, LevelDebug, message, fields...)
}

func (l *Logger) TraceContext(ctx context.Context, message string, fields ...Field) error {
	return l.LogContext(ctx, LevelTrace, message, fields...)
}

func (l *Logger) EventContext(ctx context.Context, value Event) error {
	return l.Event(withParent(ctx, value))
}

type spanContextKey struct{}

func ContextWithSpan(ctx context.Context, value *Span) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	return context.WithValue(ctx, spanContextKey{}, value)
}

func SpanFromContext(ctx context.Context) (*Span, bool) {
	if ctx == nil {
		return nil, false
	}

	value, ok := ctx.Value(spanContextKey{}).(*Span)

	return value, ok && value != nil
}

func withParent(ctx context.Context, value Event) Event {
	if value.Parent == nil {
		value.Parent, _ = SpanFromContext(ctx)
	}

	return value
}
