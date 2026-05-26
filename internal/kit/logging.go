package kit

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"go.opentelemetry.io/otel/trace"

	"google.golang.org/grpc/metadata"
)

type traceKey struct{}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceKey{}, traceID)
}

func TraceID(ctx context.Context) string {
	if v, ok := ctx.Value(traceKey{}).(string); ok && v != "" {
		return v
	}
	sc := trace.SpanFromContext(ctx).SpanContext()
	if sc.IsValid() {
		return sc.TraceID().String()
	}
	return ""
}

func TraceIDFromIncoming(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-trace-id"); len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

type LogFormat string

const (
	FormatJSON    LogFormat = "json"
	FormatConsole LogFormat = "console"
)

type LogConfig struct {
	Level  string
	Format LogFormat
	Output io.Writer
}

// ctxHandler auto-injects trace_id from context into log records.
// It only works when slog.LogAttrs(ctx, ...) or Logger.LogAttrs(ctx, ...) is used.
// For direct slog.Info("msg") calls, trace_id will not appear — callers should use the
// Context-aware helpers (LogInfo, LogError) instead.
type ctxHandler struct {
	handler slog.Handler
}

func (h *ctxHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

func (h *ctxHandler) Handle(ctx context.Context, r slog.Record) error {
	if tid := TraceID(ctx); tid != "" {
		r.AddAttrs(slog.String("trace_id", tid))
	}
	return h.handler.Handle(ctx, r)
}

func (h *ctxHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ctxHandler{handler: h.handler.WithAttrs(attrs)}
}

func (h *ctxHandler) WithGroup(name string) slog.Handler {
	return &ctxHandler{handler: h.handler.WithGroup(name)}
}

func NewLogger(service string, cfg LogConfig) *slog.Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}
	level := parseLevel(cfg.Level)
	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	switch cfg.Format {
	case FormatConsole:
		handler = slog.NewTextHandler(cfg.Output, opts)
	default:
		handler = slog.NewJSONHandler(cfg.Output, opts)
	}
	handler = &ctxHandler{handler: handler}
	logger := slog.New(handler).With("service", service)
	slog.SetDefault(logger)
	return logger
}

func InitLogger(service string) *slog.Logger {
	format := FormatConsole
	if Env("LOG_FORMAT", "console") == "json" {
		format = FormatJSON
	}
	return NewLogger(service, LogConfig{
		Level:  Env("LOG_LEVEL", "info"),
		Format: format,
	})
}

// Context-aware logging helpers. These inject trace_id from the context automatically.
func LogInfo(ctx context.Context, msg string, args ...any) {
	args = appendTraceID(ctx, args)
	slog.Default().Info(msg, args...)
}

func LogError(ctx context.Context, msg string, err error, args ...any) {
	if err != nil {
		args = append([]any{"error", err.Error()}, args...)
	}
	args = appendTraceID(ctx, args)
	slog.Default().Error(msg, args...)
}

func LogWarn(ctx context.Context, msg string, args ...any) {
	args = appendTraceID(ctx, args)
	slog.Default().Warn(msg, args...)
}

func LogDebug(ctx context.Context, msg string, args ...any) {
	args = appendTraceID(ctx, args)
	slog.Default().Debug(msg, args...)
}

func appendTraceID(ctx context.Context, args []any) []any {
	if tid := TraceID(ctx); tid != "" {
		return append([]any{"trace_id", tid}, args...)
	}
	return args
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
