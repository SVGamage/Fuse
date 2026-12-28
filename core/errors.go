package core

import (
	"errors"
	"net/http"
)

// ErrorHandler responds to an error returned by a handler or middleware.
type ErrorHandler func(*Context, error)

// HTTPError is an error with an HTTP status. The default error handler sends its
// message to the client.
type HTTPError struct {
	// Code is the HTTP status.
	Code int
	// Message is sent to the client. Empty means the standard status text.
	Message string
}

// NewHTTPError returns an error that the default error handler turns into a
// response with the given status. The message is sent to the client, so leave
// internal details out of it. An empty message becomes the standard status text.
func NewHTTPError(code int, message string) *HTTPError {
	return &HTTPError{Code: code, Message: message}
}

// Error returns the message, or the standard status text if there is none.
func (e *HTTPError) Error() string {
	if e == nil {
		return http.StatusText(http.StatusInternalServerError)
	}

	if e.Message != "" {
		return e.Message
	}

	return http.StatusText(e.StatusCode())
}

// StatusCode returns the HTTP status, or 500 if Code is not a valid status.
func (e *HTTPError) StatusCode() int {
	if e == nil {
		return http.StatusInternalServerError
	}

	if e.Code < 100 || e.Code > 999 {
		return http.StatusInternalServerError
	}

	return e.Code
}

type statusCoder interface {
	StatusCode() int
}

func statusCodeFromError(err error) (int, bool) {
	if err == nil {
		return 0, false
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return http.StatusRequestEntityTooLarge, true
	}

	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.StatusCode(), true
	}

	var coder statusCoder
	if errors.As(err, &coder) {
		code := coder.StatusCode()
		if code >= 100 && code <= 999 {
			return code, true
		}
	}

	return 0, false
}
