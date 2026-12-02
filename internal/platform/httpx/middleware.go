package httpx

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"
)

type Middleware func(http.Handler) http.Handler

// Chain:Its a fuction that will backwardly iterate over the middlewares and wrap into the handler so the oldest or ones get at the top of the middlewares sequence
func Chain(h http.Handler, mw ...Middleware) http.Handler {
	for _, prev := range slices.Backward(mw) {
		h = prev(h)
	}
	return h
}

// status recorder is just the wrapper struct which will take all the fields to responsewrite and just add the status and bytes field which we have added
type StatusRecorder struct {
	http.ResponseWriter
	status int // will store the status of the request
	bytes  int // will show how much bytes of response came
}

// Custom Writeheader function add the functionality ...r
func (w *StatusRecorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

// Custom Write function to handle the write functionality ...r
func (w *StatusRecorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

// Unwrap - Unwrap is the function that will flush the Status Recorder instance and written the original http.ResponseWrite
func (w *StatusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// AccessLog : Logs the line after the request which contains the http method , status , path , response durration and response size
func AccessLog(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &StatusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)

			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			level := slog.LevelInfo
			if rec.status >= 500 {
				level = slog.LevelError
			}
			logger.LogAttrs(r.Context(), level, "request", slog.String("method", r.Method), slog.String("path", r.URL.Path), slog.Int("status", rec.status), slog.Duration("duration", time.Since(start)), slog.Int("bytes", rec.bytes))
		})
	}
}

// Recover :function converts the panic in 500 server error and log the error
func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				// logger logs with LevelError with context
				logger.ErrorContext(r.Context(), "panic recovered", "panic", v, "stack", string(debug.Stack()))
				writeError(w, r, http.StatusInternalServerError, errorDetail{
					Code:    "internal",
					Message: "internal server error",
				})
			}()
			next.ServeHTTP(w, r)
		})
	}
}
