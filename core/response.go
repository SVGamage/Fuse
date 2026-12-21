package core

import (
	"bufio"
	"io"
	"net"
	"net/http"
)

// responseWriter wraps the underlying writer so the Context learns about every
// response write, flush and hijack, not only the ones made through c.Status.
// It lives inside the Context to avoid a separate allocation per request.
type responseWriter struct {
	http.ResponseWriter
	ctx *Context
}

func newContext(w http.ResponseWriter, r *http.Request) *Context {
	c := &Context{Request: r}
	c.tracker = responseWriter{ResponseWriter: w, ctx: c}
	c.Writer = &c.tracker
	return c
}

// markStatus records the first final status. Informational statuses other than
// 101 are not final, so they are ignored.
func (c *Context) markStatus(code int) {
	if c.statusWritten {
		return
	}

	if code < http.StatusOK && code != http.StatusSwitchingProtocols {
		return
	}

	c.statusCode = code
	c.statusWritten = true
}

func (w *responseWriter) WriteHeader(code int) {
	w.ResponseWriter.WriteHeader(code)
	w.ctx.markStatus(code)
}

func (w *responseWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseWriter.Write(p)
	w.ctx.markStatus(http.StatusOK)
	return n, err
}

func (w *responseWriter) WriteString(s string) (int, error) {
	n, err := io.WriteString(w.ResponseWriter, s)
	w.ctx.markStatus(http.StatusOK)
	return n, err
}

func (w *responseWriter) ReadFrom(r io.Reader) (int64, error) {
	n, err := io.Copy(w.ResponseWriter, r)
	if n > 0 {
		w.ctx.markStatus(http.StatusOK)
	}
	return n, err
}

func (w *responseWriter) Flush() {
	_ = w.FlushError()
}

func (w *responseWriter) FlushError() error {
	err := http.NewResponseController(w.ResponseWriter).Flush()
	if err == nil {
		w.ctx.markStatus(http.StatusOK)
	}
	return err
}

func (w *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.ctx.markStatus(http.StatusSwitchingProtocols)
	}
	return conn, rw, err
}

func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
