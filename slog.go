package slogmask

import (
	"context"
	"log/slog"
)

// Handler wraps a slog.Handler and redacts records before they are written.
type Handler struct {
	next   slog.Handler
	masker *Masker
}

// NewHandler wraps next with a redacting slog handler.
func NewHandler(next slog.Handler, opts ...Option) slog.Handler {
	return &Handler{
		next:   next,
		masker: New(opts...),
	}
}

func (h *Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *Handler) Handle(ctx context.Context, r slog.Record) error {
	nr := slog.NewRecord(r.Time, r.Level, h.masker.String(r.Message), r.PC)
	r.Attrs(func(attr slog.Attr) bool {
		nr.AddAttrs(h.maskAttr(attr))
		return true
	})
	return h.next.Handle(ctx, nr)
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	masked := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		masked[i] = h.maskAttr(attr)
	}
	return &Handler{
		next:   h.next.WithAttrs(masked),
		masker: h.masker,
	}
}

func (h *Handler) WithGroup(name string) slog.Handler {
	return &Handler{
		next:   h.next.WithGroup(name),
		masker: h.masker,
	}
}

func (h *Handler) maskAttr(attr slog.Attr) slog.Attr {
	if attr.Equal(slog.Attr{}) {
		return attr
	}
	if h.masker.isSensitiveKey(attr.Key) {
		return slog.String(attr.Key, h.masker.mask)
	}
	attr.Value = h.maskValue(attr.Key, attr.Value)
	return attr
}

func (h *Handler) maskValue(key string, value slog.Value) slog.Value {
	value = value.Resolve()
	switch value.Kind() {
	case slog.KindString:
		return slog.StringValue(h.masker.String(value.String()))
	case slog.KindGroup:
		attrs := value.Group()
		masked := make([]slog.Attr, len(attrs))
		for i, attr := range attrs {
			masked[i] = h.maskAttr(attr)
		}
		return slog.GroupValue(masked...)
	case slog.KindAny:
		return slog.AnyValue(h.masker.Value(value.Any()))
	default:
		return value
	}
}
