package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/apperr"
)

type errorBody struct {
	Error errorDetail `json:"error`
}

type errorDetail struct {
	Code      string            `json:"code`
	Message   string            `json:"message"`
	RequestId string            `json:"request_id,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
}

// classify :func will classify the function and return the status code and related messsage string
func classify(err error) (int, string) {
	var reqErr *requestError
	var valErr *apperr.ValidationError

	switch {
	case errors.As(err, &reqErr):
		return reqErr.status, reqErr.message
	case errors.As(err, &valErr):
		return http.StatusUnprocessableEntity, "invalid_input"
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict, "conflict"
	default:
		return http.StatusInternalServerError, "server error"
	}
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	status, code := classify(err)
	errBody := &errorDetail{Code: code, Message: err.Error()}
	if valErr, ok := errors.AsType[*apperr.ValidationError](err); ok {
		errBody.Fields = valErr.Fields
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "request failed", "err", err)
		errBody.Message = "Internal Server Error"
	}
	writeError(w, r, status, *errBody)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, d errorDetail) {
	d.RequestId = RequestIDForm(r.Context())
	// json marshalling to convert the errordetail struct to byte array
	body, _ := json.Marshal(errorBody{Error: d})
	writeBody(w, status, body)
}

// NotFound - Wrapper function that will handle the not found errors acorss the application ...r
func NotFound(w http.ResponseWriter, r *http.Request) {
	Error(w, r, fmt.Errorf("route %w", apperr.ErrNotFound))
}
