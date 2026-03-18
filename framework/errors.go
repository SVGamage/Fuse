package framework

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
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

	if errors.Is(err, errInvalidJSONContentType) {
		return http.StatusUnsupportedMediaType, true
	}

	if errors.Is(err, errMultipleJSONValues) {
		return http.StatusBadRequest, true
	}

	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return http.StatusBadRequest, true
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return http.StatusRequestEntityTooLarge, true
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return http.StatusBadRequest, true
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return http.StatusBadRequest, true
	}

	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		return http.StatusBadRequest, true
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
