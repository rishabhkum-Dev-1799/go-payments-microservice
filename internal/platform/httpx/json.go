package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// json response write up functions to be used along the api's
// Write json is the function that will convert the json into proper response structure and send it ...r
func WriteJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	body, err := json.Marshal(v) // the json marshal converts any body type to byte array
	if err != nil {
		Error(w, r, fmt.Errorf("encode response:%w", err))
		return
	}
	writeBody(w, status, body)
}

// writeBody is the common function that will add headers and append the body in the response object ...r
func writeBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}

// request error is the error defining with the request itself like improper request and different things
type requestError struct {
	status  int
	code    string
	message string
}

func (err *requestError) Error() string {
	return err.message
}

func badRequest(message string) error {
	return &requestError{message: message, code: "bad_request", status: http.StatusBadRequest}
}

func DecodeError(err error) error

//
