package logging

import (
	"context"
	"log/slog"
	"slices"
)

// this file is created to handle the extra attributes and set it into the logger for the logging mainly the context attrbutes
type attrsKey struct{}

// With is the function that returns the copy of the context having the attrs , Loggers made with new Adds to them to every line logged with that context
func With(ctx context.Context, attr ...slog.Attr) context.Context {
	prev, _ := ctx.Value(attrsKey{}).([]slog.Attr)
	return context.WithValue(ctx, attrsKey{}, slices.Concat(prev, attr))
}

type ContextHandler struct {
	slog.Handler
}

// This function take all the attribute stored in the context and append in the record and pass it real slog handler
func (h ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	// here we hack our own attributes and append in the slog attributes
	if attr, ok := ctx.Value(attrsKey{}).([]slog.Attr); ok {
		r.AddAttrs(attr...)
	}
	return h.Handler.Handle(ctx, r)
}

// With attr and with Group should also wrap our context handler ..r
func (h ContextHandler) WithAttr(attrs []slog.Attr) slog.Handler {
	return ContextHandler{h.Handler.WithAttrs(attrs)}
}

func (h ContextHandler) WithGroup(name string) slog.Handler {
	return ContextHandler{h.Handler.WithGroup(name)}
}
