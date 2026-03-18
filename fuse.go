package fuse

import (
	"time"

	"github.com/SVGamage/Fuse/core"
)

type (
	App          = core.App
	Context      = core.Context
	Group        = core.Group
	HandlerFunc  = core.HandlerFunc
	Middleware   = core.Middleware
	ErrorHandler = core.ErrorHandler
	HTTPError    = core.HTTPError
	CORSOptions  = core.CORSOptions
)

const RequestIDHeader = core.RequestIDHeader

func New() *App {
	return core.New()
}

func NewHTTPError(code int, message string) *HTTPError {
	return core.NewHTTPError(code, message)
}

func Recover() Middleware {
	return core.Recover()
}

func Logger() Middleware {
	return core.Logger()
}

func RequestID() Middleware {
	return core.RequestID()
}

func CORS(opts CORSOptions) Middleware {
	return core.CORS(opts)
}

func BodyLimit(maxBytes int64) Middleware {
	return core.BodyLimit(maxBytes)
}

func Timeout(d time.Duration) Middleware {
	return core.Timeout(d)
}
