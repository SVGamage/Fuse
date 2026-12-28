package core

import (
	"net/http"
	"strings"
)

var allMethods = []string{
	http.MethodGet,
	http.MethodPost,
	http.MethodPut,
	http.MethodPatch,
	http.MethodDelete,
	http.MethodOptions,
	http.MethodConnect,
	http.MethodTrace,
}

// App is an HTTP router with middleware and central error handling. It implements
// http.Handler. Create one with New.
//
// Set the app up before serving: registering routes or calling Use, OnError,
// NotFound or StrictSlash while requests are being served is not safe.
type App struct {
	mux         *http.ServeMux
	middleware  []Middleware
	handler     HandlerFunc
	notFound    HandlerFunc
	onError     ErrorHandler
	strictSlash bool
}

// New returns an empty App, ready for middleware and routes.
func New() *App {
	a := &App{}
	a.init()
	return a
}

func (a *App) init() {
	if a.mux == nil {
		a.mux = http.NewServeMux()
	}

	if a.handler == nil {
		a.handler = a.dispatch
	}

	if a.notFound == nil {
		a.notFound = func(c *Context) error {
			return c.Text(http.StatusNotFound, http.StatusText(http.StatusNotFound))
		}
	}

	if a.onError == nil {
		a.onError = func(c *Context, err error) {
			if c == nil || c.Writer == nil {
				return
			}

			if c.statusWritten {
				return
			}

			if code, ok := statusCodeFromError(err); ok {
				writeErrorFallback(c, code, err.Error())
				return
			}

			writeErrorFallback(c, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		}
	}
}

// Use adds global middleware, which runs in the order given, on every request,
// including those that end in a 404 or 405. It applies to all routes, whether they
// are registered before or after the call.
//
// Global middleware runs before routing, so Context.Param returns "" until next
// returns. Put access checks that depend on path parameters in group middleware.
func (a *App) Use(mw ...Middleware) {
	a.init()
	for _, m := range mw {
		if m != nil {
			a.middleware = append(a.middleware, m)
		}
	}

	a.handler = chainMiddleware(a.dispatch, a.middleware...)
}

// OnError replaces the handler for errors returned by handlers and middleware,
// including the 405 for a wrong method. A nil fn is ignored.
//
// The default handler uses the error's StatusCode method if it has one, sends 413
// for a body over the limit, and sends a generic 500 for anything else. It responds with JSON when the client accepts
// it, and writes nothing if a response has already started.
func (a *App) OnError(fn ErrorHandler) {
	a.init()
	if fn == nil {
		return
	}

	a.onError = fn
}

// NotFound replaces the handler for requests that match no route. A nil h is
// ignored.
func (a *App) NotFound(h HandlerFunc) {
	a.init()
	if h == nil {
		return
	}

	a.notFound = h
}

// StrictSlash controls whether /users and /users/ are different routes. When
// enabled, each matches only itself. By default, a trailing slash in a registered
// path is dropped, so Get("/users/") serves /users. Call it before registering
// routes or groups.
func (a *App) StrictSlash(enabled bool) {
	a.init()
	a.strictSlash = enabled
}

// Get registers h for GET and HEAD requests to path. See On for path syntax.
func (a *App) Get(path string, h HandlerFunc) {
	a.on(http.MethodGet, path, h)
}

// Post registers h for POST requests to path. See On for path syntax.
func (a *App) Post(path string, h HandlerFunc) {
	a.on(http.MethodPost, path, h)
}

// Put registers h for PUT requests to path. See On for path syntax.
func (a *App) Put(path string, h HandlerFunc) {
	a.on(http.MethodPut, path, h)
}

// Patch registers h for PATCH requests to path. See On for path syntax.
func (a *App) Patch(path string, h HandlerFunc) {
	a.on(http.MethodPatch, path, h)
}

// Delete registers h for DELETE requests to path. See On for path syntax.
func (a *App) Delete(path string, h HandlerFunc) {
	a.on(http.MethodDelete, path, h)
}

// All registers h for every standard HTTP method on path. See On for path syntax.
func (a *App) All(path string, h HandlerFunc) {
	for _, method := range allMethods {
		a.on(method, path, h)
	}
}

// On registers h for requests with the given method and path.
//
// Paths use the http.ServeMux syntax: {name} matches one segment and {name...}
// matches the rest of the path. Read the values with Context.Param. The path "/"
// matches only the root; use "/{path...}" to match everything.
//
// On panics if h is nil or the route conflicts with an existing one.
func (a *App) On(method string, path string, h HandlerFunc) {
	a.on(method, path, h)
}

func (a *App) on(method string, path string, h HandlerFunc, routeMiddleware ...Middleware) {
	a.init()

	if h == nil {
		panic("framework: handler must not be nil")
	}

	fullPath := normalizePath(path, a.strictSlash)
	if strings.HasSuffix(fullPath, "/") {
		fullPath += "{$}"
	}
	pattern := method + " " + fullPath
	handler := chainMiddleware(h, routeMiddleware...)

	a.mux.Handle(pattern, routeHandler(func(w http.ResponseWriter, r *http.Request) {
		cw := w.(*captureWriter)
		cw.matched = true
		cw.ctx.Request = r
		cw.err = handler(cw.ctx)
	}))
}

// ServeHTTP implements http.Handler.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.init()
	c := newContext(w, r)
	if err := a.handler(c); err != nil {
		a.onError(c, err)
	}
}

func normalizePath(path string, strictSlash bool) string {
	if path == "" {
		return "/"
	}

	if path[0] != '/' {
		path = "/" + path
	}

	if !strictSlash && len(path) > 1 {
		path = strings.TrimRight(path, "/")
		if path == "" {
			return "/"
		}
	}

	return path
}

func joinPaths(prefix string, path string, strictSlash bool) string {
	prefixPath := normalizePath(prefix, strictSlash)
	routePath := normalizePath(path, strictSlash)

	if prefixPath == "/" {
		return routePath
	}

	if routePath == "/" {
		return prefixPath
	}

	joined := strings.TrimRight(prefixPath, "/") + "/" + strings.TrimLeft(routePath, "/")
	if !strictSlash && len(joined) > 1 {
		joined = strings.TrimRight(joined, "/")
		if joined == "" {
			return "/"
		}
	}

	return joined
}

func appendMiddleware(base []Middleware, extra ...Middleware) []Middleware {
	chain := make([]Middleware, 0, len(base)+len(extra))
	chain = append(chain, base...)
	for _, mw := range extra {
		if mw != nil {
			chain = append(chain, mw)
		}
	}

	return chain
}

func chainMiddleware(h HandlerFunc, mws ...Middleware) HandlerFunc {
	if h == nil {
		return nil
	}

	wrapped := h
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] == nil {
			continue
		}
		wrapped = mws[i](wrapped)
	}

	return wrapped
}

func writeErrorFallback(c *Context, code int, message string) {
	if message == "" {
		message = http.StatusText(code)
	}

	if prefersJSON(c.Request) {
		_ = c.JSON(code, map[string]string{"error": message})
		return
	}

	_ = c.Text(code, message)
}

func prefersJSON(r *http.Request) bool {
	if r == nil {
		return false
	}

	accept := strings.ToLower(r.Header.Get("Accept"))
	return strings.Contains(accept, "application/json")
}
