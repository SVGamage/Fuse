package framework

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

type App struct {
	mux         *http.ServeMux
	middleware  []Middleware
	notFound    HandlerFunc
	onError     ErrorHandler
	strictSlash bool
}

func New() *App {
	a := &App{}
	a.init()
	return a
}

func (a *App) init() {
	if a.mux == nil {
		a.mux = http.NewServeMux()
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

func (a *App) Use(mw ...Middleware) {
	a.init()
	for _, m := range mw {
		if m != nil {
			a.middleware = append(a.middleware, m)
		}
	}
}

func (a *App) OnError(fn ErrorHandler) {
	a.init()
	if fn == nil {
		return
	}

	a.onError = fn
}

func (a *App) NotFound(h HandlerFunc) {
	a.init()
	if h == nil {
		return
	}

	a.notFound = h
}

func (a *App) StrictSlash(enabled bool) {
	a.init()
	a.strictSlash = enabled
}

func (a *App) Get(path string, h HandlerFunc) {
	a.on(http.MethodGet, path, h)
}

func (a *App) Post(path string, h HandlerFunc) {
	a.on(http.MethodPost, path, h)
}

func (a *App) Put(path string, h HandlerFunc) {
	a.on(http.MethodPut, path, h)
}

func (a *App) Patch(path string, h HandlerFunc) {
	a.on(http.MethodPatch, path, h)
}

func (a *App) Delete(path string, h HandlerFunc) {
	a.on(http.MethodDelete, path, h)
}

func (a *App) All(path string, h HandlerFunc) {
	for _, method := range allMethods {
		a.on(method, path, h)
	}
}

func (a *App) On(method string, path string, h HandlerFunc) {
	a.on(method, path, h)
}

func (a *App) on(method string, path string, h HandlerFunc, routeMiddleware ...Middleware) {
	a.init()

	if h == nil {
		panic("framework: handler must not be nil")
	}

	fullPath := normalizePath(path, a.strictSlash)
	pattern := method + " " + fullPath
	middlewareChain := appendMiddleware(a.middleware, routeMiddleware...)

	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		ctx := &Context{Writer: w, Request: r}
		handler := chainMiddleware(h, middlewareChain...)
		if err := handler(ctx); err != nil {
			a.onError(ctx, err)
		}
	})
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.init()
	_, pattern := a.mux.Handler(r)
	if pattern == "" {
		ctx := &Context{Writer: w, Request: r}
		if err := a.notFound(ctx); err != nil {
			a.onError(ctx, err)
		}
		return
	}

	if a.strictSlash && slashMismatch(pattern, r.URL.Path) {
		ctx := &Context{Writer: w, Request: r}
		if err := a.notFound(ctx); err != nil {
			a.onError(ctx, err)
		}
		return
	}

	a.mux.ServeHTTP(w, r)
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

func slashMismatch(pattern string, requestPath string) bool {
	routePath := pattern
	if parts := strings.SplitN(pattern, " ", 2); len(parts) == 2 {
		routePath = parts[1]
	}

	if routePath == "/" {
		return false
	}

	routeHasSlash := strings.HasSuffix(routePath, "/")
	requestHasSlash := strings.HasSuffix(requestPath, "/")

	return routeHasSlash != requestHasSlash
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
