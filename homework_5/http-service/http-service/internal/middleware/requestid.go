package middleware

import (
	"log/slog"
	"net/http"

	"github.com/intamyuto/http-service/internal/contextex"
	"github.com/intamyuto/http-service/internal/idgen"
	"github.com/intamyuto/http-service/internal/logger"
)

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// before next logic

		requestId := idgen.UUIDv7()

		ctx := r.Context()

		ctx = contextex.WithRequestId(ctx, requestId)

		ctx = logger.With(ctx, slog.String("request_id", requestId))

		next.ServeHTTP(w, r.WithContext(ctx))

		// after next logic
	})
}
