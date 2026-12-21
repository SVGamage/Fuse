package core

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strings"
)

var errNoResponseWriter = errors.New("framework: response writer is nil")
var errNoRequest = errors.New("framework: request is nil")
var errInvalidJSONContentType = &bindError{err: errors.New("framework: content type must be application/json"), code: http.StatusUnsupportedMediaType}
var errMultipleJSONValues = &bindError{err: errors.New("framework: request body must contain only one JSON value"), code: http.StatusBadRequest}
var errInvalidBodyLimit = errors.New("framework: body limit must be greater than zero")

// bindError marks a failure caused by the client's request, with the status it deserves.
type bindError struct {
	err  error
	code int
}

func (e *bindError) Error() string   { return e.err.Error() }
func (e *bindError) Unwrap() error   { return e.err }
func (e *bindError) StatusCode() int { return e.code }

// bindingError classifies err from request decoding as a client error (400).
// Errors that carry their own meaning are returned unchanged.
func bindingError(err error) error {
	if err == nil || keepsOwnMeaning(err) {
		return err
	}

	return &bindError{err: err, code: http.StatusBadRequest}
}

// keepsOwnMeaning reports whether err from request decoding must not become a
// 400: a body over the limit (413), a bad destination, file system or network
// failure (500), and context errors that the timeout middleware recognises.
func keepsOwnMeaning(err error) bool {
	var maxBytesErr *http.MaxBytesError
	var invalidUnmarshalErr *json.InvalidUnmarshalError
	var pathErr *fs.PathError
	return errors.As(err, &maxBytesErr) ||
		errors.As(err, &invalidUnmarshalErr) ||
		errors.As(err, &pathErr) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) ||
		isNetworkError(err)
}

// isNetworkError reports whether err is a net.Error from the connection. Some
// parse errors in net and net/url also satisfy net.Error, but they describe
// the client's data.
func isNetworkError(err error) bool {
	var netErr net.Error
	if !errors.As(err, &netErr) {
		return false
	}

	switch e := netErr.(type) {
	case *net.ParseError, *net.AddrError:
		return false
	case *url.Error:
		return e.Op != "parse"
	}

	return true
}

type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request

	statusCode    int
	statusWritten bool
	tracker       responseWriter
	capture       captureWriter

	disallowUnknownJSONFields bool
}

// DisallowUnknownJSONFields controls whether BindJSON rejects unknown object fields.
// By default, unknown fields are allowed.
func (c *Context) DisallowUnknownJSONFields(enabled bool) {
	if c == nil {
		return
	}

	c.disallowUnknownJSONFields = enabled
}

func (c *Context) Param(name string) string {
	if c == nil || c.Request == nil {
		return ""
	}

	return c.Request.PathValue(name)
}

func (c *Context) Query(name string) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}

	return c.Request.URL.Query().Get(name)
}

func (c *Context) Header(name string) string {
	if c == nil || c.Request == nil {
		return ""
	}

	return c.Request.Header.Get(name)
}

func (c *Context) SetHeader(name, value string) {
	if c == nil || c.Writer == nil {
		return
	}

	c.Writer.Header().Set(name, value)
}

func (c *Context) Status(code int) {
	if c == nil || c.Writer == nil {
		return
	}

	if c.statusWritten {
		return
	}

	c.Writer.WriteHeader(code)
	c.markStatus(code)
}

func (c *Context) Text(code int, body string) error {
	if c == nil || c.Writer == nil {
		return errNoResponseWriter
	}

	c.SetHeader("Content-Type", "text/plain; charset=utf-8")
	c.Status(code)
	_, err := io.WriteString(c.Writer, body)
	return err
}

func (c *Context) JSON(code int, v any) error {
	if c == nil || c.Writer == nil {
		return errNoResponseWriter
	}

	body, err := json.Marshal(v)
	if err != nil {
		return err
	}

	c.SetHeader("Content-Type", "application/json")
	c.Status(code)
	_, err = c.Writer.Write(body)
	return err
}

func (c *Context) HTML(code int, html string) error {
	if c == nil || c.Writer == nil {
		return errNoResponseWriter
	}

	c.SetHeader("Content-Type", "text/html; charset=utf-8")
	c.Status(code)
	_, err := io.WriteString(c.Writer, html)
	return err
}

func (c *Context) Redirect(code int, location string) error {
	if c == nil || c.Writer == nil {
		return errNoResponseWriter
	}

	if c.Request == nil {
		c.SetHeader("Location", location)
		c.Status(code)
		return nil
	}

	http.Redirect(c.Writer, c.Request, location, code)
	c.markStatus(code)
	return nil
}

// BindJSON decodes a JSON request body into dst.
// Unknown fields are accepted unless DisallowUnknownJSONFields(true) is set.
func (c *Context) BindJSON(dst any) error {
	if c == nil || c.Request == nil {
		return errNoRequest
	}

	if !isJSONContentType(c.Request.Header.Get("Content-Type")) {
		return errInvalidJSONContentType
	}

	body := c.Request.Body
	if body == nil {
		body = http.NoBody
	}

	decoder := json.NewDecoder(body)
	if c.disallowUnknownJSONFields {
		decoder.DisallowUnknownFields()
	}

	if err := decoder.Decode(dst); err != nil {
		return bindingError(err)
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if keepsOwnMeaning(err) {
			return err
		}

		return errMultipleJSONValues
	}

	return nil
}

func (c *Context) BindForm() (url.Values, error) {
	if c == nil || c.Request == nil {
		return nil, errNoRequest
	}

	if err := c.Request.ParseForm(); err != nil {
		return nil, bindingError(err)
	}

	return c.Request.Form, nil
}

func (c *Context) ParseMultipartForm(maxMemory int64) error {
	if c == nil || c.Request == nil {
		return errNoRequest
	}

	return bindingError(c.Request.ParseMultipartForm(maxMemory))
}

func (c *Context) FormFile(key string) (multipart.File, *multipart.FileHeader, error) {
	if c == nil || c.Request == nil {
		return nil, nil, errNoRequest
	}

	file, header, err := c.Request.FormFile(key)
	return file, header, bindingError(err)
}

func (c *Context) LimitBody(maxBytes int64) error {
	if c == nil || c.Request == nil {
		return errNoRequest
	}

	if c.Writer == nil {
		return errNoResponseWriter
	}

	if maxBytes <= 0 {
		return errInvalidBodyLimit
	}

	// MaxBytesReader closes the connection through the server's own writer,
	// which a wrapper hides.
	w := c.Writer
	if tracked, ok := w.(*responseWriter); ok {
		w = tracked.ResponseWriter
	}

	body := c.Request.Body
	if body == nil {
		body = http.NoBody
	}

	c.Request.Body = http.MaxBytesReader(w, body, maxBytes)
	return nil
}

func isJSONContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}

	mediaType = strings.ToLower(mediaType)
	if mediaType == "application/json" {
		return true
	}

	return strings.HasSuffix(mediaType, "+json")
}
