// Package fuse is a small HTTP framework inspired by Hono, built only on the Go
// standard library.
//
// Handlers receive a Context and return an error:
//
//	app := fuse.New()
//	app.Use(fuse.Recover(), fuse.Logger())
//
//	app.Get("/users/{id}", func(c *fuse.Context) error {
//		return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
//	})
//
//	log.Fatal(fuse.ServeGraceful(":8080", app, 10*time.Second))
//
// Errors returned by handlers and middleware go to one place, App.OnError.
package fuse

import (
	"context"
	"net/http"
	"time"

	"github.com/SVGamage/Fuse/core"
)

type (
	// App is an HTTP router with middleware and central error handling. Create one
	// with New.
	App = core.App
	// Context holds one request and its response, with helpers for both.
	Context = core.Context
	// Group registers routes that share a path prefix and middleware.
	Group = core.Group
	// HandlerFunc handles a request. A returned error goes to the app's error
	// handler.
	HandlerFunc = core.HandlerFunc
	// Middleware wraps a handler with extra behavior. Its outer function runs
	// during setup, so keep per-request state inside the returned handler.
	Middleware = core.Middleware
	// ErrorHandler responds to an error returned by a handler or middleware.
	ErrorHandler = core.ErrorHandler
	// HTTPError is an error with an HTTP status.
	HTTPError = core.HTTPError
	// CORSOptions configures CORS.
	CORSOptions = core.CORSOptions
	// GracefulConfig configures ServeGracefulWithConfig.
	GracefulConfig = core.GracefulConfig
)

// RequestIDHeader is the header that RequestID reads and sets.
const RequestIDHeader = core.RequestIDHeader

// New returns an empty App, ready for middleware and routes.
func New() *App {
	return core.New()
}

// NewHTTPError returns an error that the default error handler turns into a
// response with the given status. The message is sent to the client, so leave
// internal details out of it. An empty message becomes the standard status text.
func NewHTTPError(code int, message string) *HTTPError {
	return core.NewHTTPError(code, message)
}

// Recover turns a panic into a generic 500 error and logs the panic value with
// its stack trace. The client never sees those details. http.ErrAbortHandler is
// panicked again, because net/http uses it to abort a response on purpose.
func Recover() Middleware {
	return core.Recover()
}

// Logger writes one line per request to the standard logger with the method,
// path, status and duration.
func Logger() Middleware {
	return core.Logger()
}

// RequestID gives every request an ID in the X-Request-ID header, on both the
// request and the response. An ID sent by the client is kept, so do not treat it
// as trusted. Handlers read it with c.Header(RequestIDHeader).
func RequestID() Middleware {
	return core.RequestID()
}

// CORS adds cross-origin headers and answers preflight requests with 204.
//
// Install it with App.Use. Group middleware runs only when a route matches, so a
// group would also need OPTIONS routes to receive preflight requests.
//
// CORS panics if AllowCredentials is combined with the "*" origin, which is also
// the default when AllowOrigins is empty.
func CORS(opts CORSOptions) Middleware {
	return core.CORS(opts)
}

// BodyLimit caps the size of request bodies. Reading past the limit fails with
// *http.MaxBytesError, which the default error handler reports as 413. maxBytes
// must be greater than zero, or every request fails.
func BodyLimit(maxBytes int64) Middleware {
	return core.BodyLimit(maxBytes)
}

// Timeout applies a context deadline to the request and returns 504 when exceeded.
// Limitation: this is cooperative and relies on handlers/middleware to respect request context cancellation.
func Timeout(d time.Duration) Middleware {
	return core.Timeout(d)
}

// ServeGraceful serves handler on addr until the process receives an interrupt or
// SIGTERM. It then stops accepting connections and waits up to shutdownTimeout
// for running requests to finish. It returns nil after a clean shutdown.
func ServeGraceful(addr string, handler http.Handler, shutdownTimeout time.Duration) error {
	return core.ServeGraceful(addr, handler, shutdownTimeout)
}

// ServeGracefulWithConfig is like ServeGraceful, with control over the timeouts
// and signals. Start from DefaultGracefulConfig and change what you need.
func ServeGracefulWithConfig(addr string, handler http.Handler, cfg GracefulConfig) error {
	return core.ServeGracefulWithConfig(addr, handler, cfg)
}

// DefaultGracefulConfig returns a 10 second shutdown timeout, a 5 second read
// header timeout, and the interrupt and SIGTERM signals.
func DefaultGracefulConfig() GracefulConfig {
	return core.DefaultGracefulConfig()
}

// ServeGracefulContext runs srv until ctx is done, then shuts it down gracefully.
// Use it to configure the http.Server yourself or to control when it stops. A
// shutdownTimeout of zero or less means the default of 10 seconds.
func ServeGracefulContext(ctx context.Context, srv *http.Server, shutdownTimeout time.Duration) error {
	return core.ServeGracefulContext(ctx, srv, shutdownTimeout)
}
