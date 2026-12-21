package core

import (
	"errors"
	"net/http"
)

type ErrorHandler func(*Context, error)

type HTTPError struct {
	Code    int
	Message string
}

func NewHTTPError(code int, message string) *HTTPError {
	return &HTTPError{Code: code, Message: message}
}

func (e *HTTPError) Error() string {
	if e == nil {
		return http.StatusText(http.StatusInternalServerError)
	}

	if e.Message != "" {
		return e.Message
	}

	return http.StatusText(e.StatusCode())
}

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
