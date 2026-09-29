package logger

import (
	"context"
	"log/slog"
	"os"
)

var (
	defaultTagName tagName = "default"
)

type tagName string

type fields struct {
	f map[string]string
}

type contextHandler struct {
	slog.Handler
}

func newContextHandler(h slog.Handler) contextHandler {
	return contextHandler{h}
}

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	t, _ := ctx.Value(defaultTagName).(fields)

	attrs := make([]slog.Attr, 0, len(t.f))
	for name, value := range t.f {
		attrs = append(attrs, slog.String(name, value))
	}
	r.AddAttrs(attrs...)

	return h.Handler.Handle(ctx, r)
}

type Logger struct {
	*slog.Logger
}

func New() *Logger {
	jsonHandler := slog.NewJSONHandler(os.Stdout, nil)
	ctxHandler := newContextHandler(jsonHandler)
	return &Logger{slog.New(&ctxHandler)}
}

func (l *Logger) WithFields(ctx context.Context, f map[string]string) context.Context {
	parent, _ := ctx.Value(defaultTagName).(fields)

	merged := make(map[string]string, len(parent.f)+len(f))
	for k, v := range parent.f {
		merged[k] = v // переписали старое
	}
	for k, v := range f {
		merged[k] = v // добавили новое
	}

	return context.WithValue(ctx, defaultTagName, fields{f: merged})
}

func (l *Logger) Info(ctx context.Context, message string, args ...any) {
	l.InfoContext(ctx, message, args...)
}

func (l *Logger) Error(ctx context.Context, err error, args ...any) {
	l.ErrorContext(ctx, err.Error(), args...)
}
