package framework

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

var errNoResponseWriter = errors.New("framework: response writer is nil")

type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request

	statusCode    int
	statusWritten bool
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

	c.statusCode = code
	c.statusWritten = true
	c.Writer.WriteHeader(code)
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
	c.statusCode = code
	c.statusWritten = true
	return nil
}
