package httpx

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"

	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/logging"
)

const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

// RequestId - Middleware will wrap the response with the context containing a valid request Id and send it accross the response header and r body that will be passed across the whole services ...r
func RequstID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestId(id) {
			id = rand.Text()
		}
		// add the request id into the context and add the logger into the context and then pass it for the response
		ctx := context.WithValue(context.Background(), requestIDKey{}, id)
		// attaching the request id in the logger ctx
		ctx = logging.With(ctx, slog.String("request_id", id))
		// Setting the response header with request id ...r
		w.Header().Set(RequestIDHeader, id)
		// serving the request with the request attached with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDForm - is the function that will help to get the request id present in the context
func RequestIDForm(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// validRequestId is the function that will check whether the request Id from the header is valid or not ...r
func validRequestId(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}
