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

// routeHandler is the handler type registered on the mux for every route. Its
// distinct type lets dispatch tell a real route from the mux's own redirect
// handler.
type routeHandler func(http.ResponseWriter, *http.Request)

func (h routeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h(w, r) }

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
		allow := cw.header.Values("Allow")
		if a.strictSlash && !strings.HasSuffix(c.Request.URL.Path, "/") {
			// The mux also counts methods registered for path + "/", which
			// strict mode treats as a different path.
			allow = a.exactAllow(c.Request, allow)
			if len(allow) == 0 {
				return a.notFound(c)
			}
		}
		if len(allow) > 0 {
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

// exactAllow keeps only the methods in allow that have a route for the exact
// request path, not for path + "/".
func (a *App) exactAllow(r *http.Request, allow []string) []string {
	var kept []string
	probe := *r
	for _, value := range allow {
		for _, method := range strings.Split(value, ",") {
			probe.Method = strings.TrimSpace(method)
			if h, _ := a.mux.Handler(&probe); isRoute(h) {
				kept = append(kept, probe.Method)
			}
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return []string{strings.Join(kept, ", ")}
}

func isRoute(h http.Handler) bool {
	_, ok := h.(routeHandler)
	return ok
}

// redirectAddsSlash reports whether the mux answered with a redirect that does
// nothing but add a trailing slash to the request path.
func redirectAddsSlash(cw *captureWriter, r *http.Request) bool {
	loc := cw.header.Get("Location")
	if loc == "" {
		return false
	}
	path, _, _ := strings.Cut(loc, "?")
	return path == r.URL.EscapedPath()+"/"
}
