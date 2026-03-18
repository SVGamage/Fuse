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

func (a *App) Get(path string, h HandlerFunc) {
	a.On(http.MethodGet, path, h)
}

func (a *App) Post(path string, h HandlerFunc) {
	a.On(http.MethodPost, path, h)
}

func (a *App) Put(path string, h HandlerFunc) {
	a.On(http.MethodPut, path, h)
}

func (a *App) Patch(path string, h HandlerFunc) {
	a.On(http.MethodPatch, path, h)
}

func (a *App) Delete(path string, h HandlerFunc) {
	a.On(http.MethodDelete, path, h)
}

func (a *App) All(path string, h HandlerFunc) {
	for _, method := range allMethods {
		a.On(method, path, h)
	}
}

func (a *App) On(method string, path string, h HandlerFunc) {
	a.init()

	if h == nil {
		panic("framework: handler must not be nil")
	}

	fullPath := normalizePath(path)
	pattern := method + " " + fullPath

	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		ctx := &Context{Writer: w, Request: r}
		handler := chainMiddleware(h, a.middleware...)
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

	a.mux.ServeHTTP(w, r)
}

func normalizePath(path string) string {
	if path == "" {
		return "/"
	}

	if path[0] != '/' {
		return "/" + path
	}

	return path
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
