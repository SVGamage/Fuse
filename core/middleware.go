package core

import (
	"log"
	"net/http"
	"runtime/debug"
)

type Middleware func(HandlerFunc) HandlerFunc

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
