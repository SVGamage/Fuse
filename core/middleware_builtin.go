package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RequestIDHeader is the header that RequestID reads and sets.
const RequestIDHeader = "X-Request-ID"

// CORSOptions configures CORS. The zero value allows any origin without
// credentials.
type CORSOptions struct {
	// AllowOrigins lists the allowed origins, such as "https://example.com". Empty
	// means "*", which allows any origin.
	AllowOrigins []string
	// AllowMethods lists the methods allowed in preflight responses. Empty means
	// GET, POST, PUT, PATCH, DELETE and OPTIONS.
	AllowMethods []string
	// AllowHeaders lists the request headers allowed in preflight responses. Empty
	// allows whatever headers the browser asks for.
	AllowHeaders []string
	// ExposeHeaders lists the response headers that browser scripts may read.
	ExposeHeaders []string
	// AllowCredentials allows cookies and HTTP authentication. It requires explicit
	// AllowOrigins.
	AllowCredentials bool
	// MaxAge is how many seconds browsers may cache a preflight response. Zero
	// leaves the header out.
	MaxAge int
}

// Logger writes one line per request to the standard logger with the method,
// path, status and duration.
func Logger() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			start := time.Now()
			err := next(c)

			status := http.StatusOK
			if c != nil && c.statusWritten {
				status = c.statusCode
			} else if err != nil {
				if code, ok := statusCodeFromError(err); ok {
					status = code
				} else {
					status = http.StatusInternalServerError
				}
			}

			method := ""
			path := ""
			if c != nil && c.Request != nil {
				method = c.Request.Method
				if c.Request.URL != nil {
					path = c.Request.URL.Path
				}
			}

			log.Printf("%s %s %d %s", method, path, status, time.Since(start))
			return err
		}
	}
}

// RequestID gives every request an ID in the X-Request-ID header, on both the
// request and the response. An ID sent by the client is kept, so do not treat it
// as trusted. Handlers read it with c.Header(RequestIDHeader).
func RequestID() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if c == nil {
				return next(c)
			}

			requestID := ""
			if c.Request != nil {
				requestID = strings.TrimSpace(c.Request.Header.Get(RequestIDHeader))
			}

			if requestID == "" {
				requestID = generateRequestID()
			}

			c.SetHeader(RequestIDHeader, requestID)
			if c.Request != nil {
				c.Request.Header.Set(RequestIDHeader, requestID)
			}

			return next(c)
		}
	}
}

// CORS adds cross-origin headers and answers preflight requests with 204.
//
// Install it with App.Use. Group middleware runs only when a route matches, so a
// group would also need OPTIONS routes to receive preflight requests.
//
// CORS panics if AllowCredentials is combined with the "*" origin, which is also
// the default when AllowOrigins is empty.
func CORS(opts CORSOptions) Middleware {
	allowMethods := opts.AllowMethods
	if len(allowMethods) == 0 {
		allowMethods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions}
	}

	allowHeaders := opts.AllowHeaders
	if len(allowHeaders) == 0 {
		allowHeaders = []string{"Content-Type", "Authorization"}
	}

	allowOrigins := opts.AllowOrigins
	if len(allowOrigins) == 0 {
		allowOrigins = []string{"*"}
	}

	hasWildcard := false
	for _, o := range allowOrigins {
		if o == "*" {
			hasWildcard = true
			break
		}
	}
	if hasWildcard && opts.AllowCredentials {
		panic(`fuse: CORS AllowCredentials requires explicit AllowOrigins, not "*"`)
	}

	allowMethodsValue := strings.Join(allowMethods, ", ")
	allowHeadersValue := strings.Join(allowHeaders, ", ")
	exposeHeadersValue := strings.Join(opts.ExposeHeaders, ", ")

	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if c == nil || c.Request == nil {
				return next(c)
			}

			if !hasWildcard && c.Writer != nil {
				c.SetHeader("Vary", appendVary(c.Writer.Header().Get("Vary"), "Origin"))
			}

			hasAllowedOrigin := false
			origin := c.Request.Header.Get("Origin")
			if origin != "" {
				allowedOrigin := matchAllowedOrigin(origin, allowOrigins)
				if allowedOrigin != "" {
					hasAllowedOrigin = true
					c.SetHeader("Access-Control-Allow-Origin", allowedOrigin)
					if opts.AllowCredentials {
						c.SetHeader("Access-Control-Allow-Credentials", "true")
					}
					if exposeHeadersValue != "" {
						c.SetHeader("Access-Control-Expose-Headers", exposeHeadersValue)
					}
				}
			}

			if isPreflight(c.Request) {
				if !hasAllowedOrigin {
					c.Status(http.StatusNoContent)
					return nil
				}

				c.SetHeader("Access-Control-Allow-Methods", allowMethodsValue)
				if reqHeaders := c.Request.Header.Get("Access-Control-Request-Headers"); reqHeaders != "" && len(opts.AllowHeaders) == 0 {
					c.SetHeader("Access-Control-Allow-Headers", reqHeaders)
				} else {
					c.SetHeader("Access-Control-Allow-Headers", allowHeadersValue)
				}
				if opts.MaxAge > 0 {
					c.SetHeader("Access-Control-Max-Age", strconv.Itoa(opts.MaxAge))
				}
				c.Status(http.StatusNoContent)
				return nil
			}

			return next(c)
		}
	}
}

// BodyLimit caps the size of request bodies. Reading past the limit fails with
// *http.MaxBytesError, which the default error handler reports as 413. maxBytes
// must be greater than zero, or every request fails.
func BodyLimit(maxBytes int64) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if err := c.LimitBody(maxBytes); err != nil {
				return err
			}
			return next(c)
		}
	}
}

// Timeout applies a context deadline to the request and returns 504 when exceeded.
// Limitation: this is cooperative and relies on handlers/middleware to respect request context cancellation.
func Timeout(d time.Duration) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if d <= 0 || c == nil || c.Request == nil {
				return next(c)
			}

			ctx, cancel := context.WithTimeout(c.Request.Context(), d)
			defer cancel()
			c.Request = c.Request.WithContext(ctx)

			err := next(c)
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					return NewHTTPError(http.StatusGatewayTimeout, http.StatusText(http.StatusGatewayTimeout))
				}
				return err
			}

			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return NewHTTPError(http.StatusGatewayTimeout, http.StatusText(http.StatusGatewayTimeout))
			}

			return nil
		}
	}
}

func isPreflight(r *http.Request) bool {
	return r != nil && r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
}

func matchAllowedOrigin(origin string, allowOrigins []string) string {
	for _, allowed := range allowOrigins {
		if allowed == "*" {
			return "*"
		}

		if strings.EqualFold(allowed, origin) {
			return origin
		}
	}

	return ""
}

func appendVary(current string, value string) string {
	if current == "" {
		return value
	}

	parts := strings.Split(current, ",")
	for _, part := range parts {
		if strings.EqualFold(strings.TrimSpace(part), value) {
			return current
		}
	}

	return current + ", " + value
}

func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}

	return hex.EncodeToString(b)
}
