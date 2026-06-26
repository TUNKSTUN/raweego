package logger

import (
	"context"
	"log/slog"
	"os"
)

// Default is the shared logger instance. Use logger.Default everywhere.
var Default *slog.Logger

// contextKey for request ID propagation.
type contextKey string

const requestIDKey contextKey = "request_id"
const userIDKey contextKey = "logger_user_id"

// Init initialises the global logger.
// In production: JSON output for log aggregators (Datadog, Cloud Logging).
// In development: human-readable text with debug level.
func Init(environment string) {
	var handler slog.Handler
	if environment == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}
	Default = slog.New(handler)
	slog.SetDefault(Default)
}

// WithRequestID stores a request ID in the context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// WithUserID stores the user ID in the context for structured logging.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

// FromContext returns a logger pre-populated with request_id and user_id if present.
func FromContext(ctx context.Context) *slog.Logger {
	l := Default
	if id, ok := ctx.Value(requestIDKey).(string); ok && id != "" {
		l = l.With("request_id", id)
	}
	if uid, ok := ctx.Value(userIDKey).(string); ok && uid != "" {
		l = l.With("user_id", uid)
	}
	return l
}

// RequestID extracts the request ID from context.
func RequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}
