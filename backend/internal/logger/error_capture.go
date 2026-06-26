package logger

import (
	"context"

	"github.com/getsentry/sentry-go"
)

// CaptureError logs the error securely via slog and pushes it to Sentry if initialized.
// It uses the request ID and user ID from the context if available.
func CaptureError(ctx context.Context, msg string, err error, additionalKeysAndValues ...any) {
	if err == nil {
		return
	}

	// Capture in Sentry
	hub := sentry.GetHubFromContext(ctx)
	if hub == nil {
		// Fallback to the global current hub if no context hub exists
		hub = sentry.CurrentHub().Clone()
	}

	hub.WithScope(func(scope *sentry.Scope) {
		if reqID := RequestID(ctx); reqID != "" {
			scope.SetTag("request_id", reqID)
		}
		if uid, ok := ctx.Value(userIDKey).(string); ok && uid != "" {
			scope.SetUser(sentry.User{ID: uid})
		}
		
		// Add additional keys to the sentry context
		if len(additionalKeysAndValues) > 0 && len(additionalKeysAndValues)%2 == 0 {
			extraData := make(map[string]interface{})
			for i := 0; i < len(additionalKeysAndValues); i += 2 {
				key, ok := additionalKeysAndValues[i].(string)
				if ok {
					extraData[key] = additionalKeysAndValues[i+1]
				}
			}
			scope.SetContext("Additional Data", extraData)
		}

		hub.CaptureException(err)
	})

	// Log structured error
	l := FromContext(ctx)
	args := append([]any{"error", err}, additionalKeysAndValues...)
	l.Error(msg, args...)
}
