package fuse

import (
	"context"
	"net/http"
	"time"

	"github.com/SVGamage/Fuse/core"
)

type (
	App            = core.App
	Context        = core.Context
	Group          = core.Group
	HandlerFunc    = core.HandlerFunc
	Middleware     = core.Middleware
	ErrorHandler   = core.ErrorHandler
	HTTPError      = core.HTTPError
	CORSOptions    = core.CORSOptions
	GracefulConfig = core.GracefulConfig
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

func ServeGraceful(addr string, handler http.Handler, shutdownTimeout time.Duration) error {
	return core.ServeGraceful(addr, handler, shutdownTimeout)
}

func ServeGracefulWithConfig(addr string, handler http.Handler, cfg GracefulConfig) error {
	return core.ServeGracefulWithConfig(addr, handler, cfg)
}

func DefaultGracefulConfig() GracefulConfig {
	return core.DefaultGracefulConfig()
}

func ServeGracefulContext(ctx context.Context, srv *http.Server, shutdownTimeout time.Duration) error {
	return core.ServeGracefulContext(ctx, srv, shutdownTimeout)
}
