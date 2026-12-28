package core

import (
	"log"
	"net/http"
	"runtime/debug"
)

// Middleware wraps a handler with extra behavior. Call next to continue, or return
// without calling it to stop the request.
//
// The outer function runs during setup, not on every request. Variables declared
// there are shared by all requests, so keep per-request state inside the returned
// handler.
type Middleware func(HandlerFunc) HandlerFunc

// Recover turns a panic into a generic 500 error and logs the panic value with
// its stack trace. The client never sees those details. http.ErrAbortHandler is
// panicked again, because net/http uses it to abort a response on purpose.
func Recover() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) (err error) {
			defer func() {
				if v := recover(); v != nil {
					if v == http.ErrAbortHandler {
						panic(v)
					}
					log.Printf("fuse: panic recovered: %v\n%s", v, debug.Stack())
					err = NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
				}
			}()

			return next(c)
		}
	}
}
