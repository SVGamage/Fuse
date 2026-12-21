package core

import (
	"net/http"
	"strings"
)

// captureWriter receives whatever the ServeMux writes itself when no route
// handler runs: 404, 405 or a redirect. dispatch inspects it and decides what
// the client sees. When a route matches, the mux calls the registered handler
// with this writer and the handler only records that it ran.
type captureWriter struct {
	ctx     *Context
	err     error
	matched bool
	header  http.Header
	code    int
	body    []byte
}

func (w *captureWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *captureWriter) WriteHeader(code int) {
	if w.code == 0 {
		w.code = code
	}
}

func (w *captureWriter) Write(p []byte) (int, error) {
	if w.code == 0 {
		w.code = http.StatusOK
	}
	w.body = append(w.body, p...)
	return len(p), nil
}

// dispatch is the innermost step of the global chain: it routes c.Request
// through the mux and maps the mux's own answers onto the App's handlers.
func (a *App) dispatch(c *Context) error {
	c.capture = captureWriter{ctx: c}
	cw := &c.capture
	a.mux.ServeHTTP(cw, c.Request)

	switch {
	case cw.matched:
		return cw.err
	case cw.code == http.StatusNotFound:
		return a.notFound(c)
	case a.strictSlash && redirectAddsSlash(cw, c.Request):
		return a.notFound(c)
	case cw.code == http.StatusMethodNotAllowed:
		if allow := cw.header.Values("Allow"); len(allow) > 0 {
			c.Writer.Header()["Allow"] = allow
		}
		return NewHTTPError(http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed))
	}

	dst := c.Writer.Header()
	for k, v := range cw.header {
		dst[k] = v
	}
	if cw.code != 0 {
		c.Writer.WriteHeader(cw.code)
	}
	if len(cw.body) > 0 {
		_, _ = c.Writer.Write(cw.body)
	}
	return nil
}

// redirectAddsSlash reports whether the mux answered with a redirect whose
// target gains a trailing slash the request did not have.
func redirectAddsSlash(cw *captureWriter, r *http.Request) bool {
	loc := cw.header.Get("Location")
	if loc == "" {
		return false
	}
	path, _, _ := strings.Cut(loc, "?")
	return strings.HasSuffix(path, "/") && !strings.HasSuffix(r.URL.Path, "/")
}
