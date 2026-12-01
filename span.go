package caelum

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrInvalidSpan  = errors.New("caelum: invalid span")
	ErrSpanClosed   = errors.New("caelum: span is closed")
	ErrSpanMismatch = errors.New("caelum: span belongs to a different logger")
)

type SpanID uint32

type Span struct {
	mu     sync.Mutex
	logger *Logger
	id     SpanID
	closed bool
}

func (l *Logger) CreateSpan(value Event) (*Span, error) {
	return l.CreateSpanContext(context.Background(), value)
}

func (l *Logger) CreateSpanContext(ctx context.Context, value Event) (*Span, error) {
	value = withParent(ctx, value)
	if err := value.Parent.check(l); err != nil {
		return nil, err
	}

	encoded, err := marshalEvent(l.capture(value, []Level{}))
	if err != nil {
		return nil, fmt.Errorf("%w: encode span: %w", ErrInvalidArgument, err)
	}

	var id uint32

	if err := l.call(value.Parent, "create span", func() int32 {
		return l.api.CreateSpan(l.handle, encoded, uintptr(len(encoded)), &id)
	}); err != nil {
		return nil, err
	}

	return &Span{logger: l, id: SpanID(id)}, nil
}

func (s *Span) ID() SpanID {
	if s == nil {
		return 0
	}

	return s.id
}

func (s *Span) Context(ctx context.Context) context.Context {
	return ContextWithSpan(ctx, s)
}

func (s *Span) Record(fields map[string]any) error {
	if s == nil {
		return ErrInvalidSpan
	}

	if err := s.check(nil); err != nil {
		return err
	}

	if fields == nil {
		fields = map[string]any{}
	}

	encoded, err := json.Marshal(normalizeFields(fields))
	if err != nil {
		return fmt.Errorf("%w: encode span fields: %w", ErrInvalidArgument, err)
	}

	_, err = s.logger.emit(s, "record span", func() int32 {
		return s.logger.api.RecordSpan(s.logger.handle, uint32(s.id), encoded, uintptr(len(encoded)))
	})

	return err
}

func (s *Span) Close() error {
	if s == nil {
		return ErrInvalidSpan
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.logger == nil || s.id == 0 {
		return ErrInvalidSpan
	}

	if s.closed {
		return nil
	}

	if err := s.logger.call(nil, "close span", func() int32 {
		return s.logger.api.CloseSpan(s.logger.handle, uint32(s.id))
	}); err != nil && !errors.Is(err, ErrClosed) {
		return err
	}

	s.closed = true

	return nil
}

func (s *Span) check(owner *Logger) error {
	if err := s.lock(owner); err != nil {
		return err
	}

	s.unlock()

	return nil
}

func (s *Span) lock(owner *Logger) error {
	if s == nil {
		return nil
	}

	s.mu.Lock()

	var err error

	switch {
	case s.logger == nil || s.id == 0:
		err = ErrInvalidSpan
	case owner != nil && s.logger != owner:
		err = ErrSpanMismatch
	case s.closed:
		err = ErrSpanClosed
	}

	if err != nil {
		s.mu.Unlock()
	}

	return err
}

func (s *Span) unlock() {
	if s != nil {
		s.mu.Unlock()
	}
}
