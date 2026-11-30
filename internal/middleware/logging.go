// Package middleware provides strict API request middleware.
package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/profmoo/mnemosyne/gen/api"
)

// NewLoggingMiddleware logs API requests, responses, and handler errors.
func NewLoggingMiddleware() api.StrictMiddlewareFunc {
	return func(f api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
			started := time.Now()
			logger := slog.Default().With("operation", operationID, "method", r.Method, "path", r.URL.Path)
			logger.LogAttrs(ctx, slog.LevelInfo, "request", logPayload(request))

			response, err := f(ctx, w, r, request)
			attrs := []slog.Attr{
				slog.Duration("duration", time.Since(started)),
				logPayload(response),
			}
			level := slog.LevelInfo
			if err != nil {
				level = slog.LevelError
				attrs = append(attrs, slog.Any("error", err))
			}
			logger.LogAttrs(ctx, level, "response", attrs...)

			return response, err
		}
	}
}

func logPayload(payload any) slog.Attr {
	body, err := json.Marshal(payload)
	if err != nil {
		return slog.String("payload_error", err.Error())
	}

	return slog.String("payload", string(body))
}
