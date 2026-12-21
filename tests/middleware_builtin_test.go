package tests

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	. "github.com/SVGamage/Fuse"
)

func TestLoggerMiddleware(t *testing.T) {
	var logs bytes.Buffer
	oldWriter := log.Writer()
	oldFlags := log.Flags()
	log.SetOutput(&logs)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	})

	app := New()
	app.Use(Logger())
	app.Get("/log", func(c *Context) error {
		return c.Text(http.StatusCreated, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/log", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusCreated {
		t.Fatalf("status = %d, want %d", got, http.StatusCreated)
	}

	line := logs.String()
	if !strings.Contains(line, "GET /log 201") {
		t.Fatalf("log line = %q, want method/path/status", line)
	}
}

func TestRequestIDMiddlewareGeneratesAndSetsHeader(t *testing.T) {
	app := New()
	app.Use(RequestID())
	app.Get("/id", func(c *Context) error {
		return c.Text(http.StatusOK, c.Header(RequestIDHeader))
	})

	req := httptest.NewRequest(http.MethodGet, "/id", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	responseID := rec.Header().Get(RequestIDHeader)
	if responseID == "" {
		t.Fatal("response request id is empty")
	}

	if got := rec.Body.String(); got != responseID {
		t.Fatalf("handler saw %q, want %q", got, responseID)
	}
}

func TestRequestIDMiddlewareUsesIncomingHeader(t *testing.T) {
	app := New()
	app.Use(RequestID())
	app.Get("/id", func(c *Context) error {
		return c.Text(http.StatusOK, c.Header(RequestIDHeader))
	})

	req := httptest.NewRequest(http.MethodGet, "/id", nil)
	req.Header.Set(RequestIDHeader, "incoming-id")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if got := rec.Header().Get(RequestIDHeader); got != "incoming-id" {
		t.Fatalf("response id = %q, want %q", got, "incoming-id")
	}
}

func TestCORSMiddlewarePreflight(t *testing.T) {
	app := New()
	hitHandler := false
	app.Use(CORS(CORSOptions{
		AllowOrigins: []string{"https://example.com"},
		AllowMethods: []string{http.MethodGet, http.MethodPost},
		AllowHeaders: []string{"Content-Type", "Authorization"},
		MaxAge:       600,
	}))
	app.All("/data", func(c *Context) error {
		hitHandler = true
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodOptions, "/data", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	req.Header.Set("Access-Control-Request-Headers", "Content-Type")
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if hitHandler {
		t.Fatal("handler was called for preflight request")
	}

	if got := rec.Code; got != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", got, http.StatusNoContent)
	}

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
		t.Fatalf("Allow-Origin = %q, want %q", got, "https://example.com")
	}

	if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST" {
		t.Fatalf("Allow-Methods = %q, want %q", got, "GET, POST")
	}

	if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, Authorization" {
		t.Fatalf("Allow-Headers = %q, want %q", got, "Content-Type, Authorization")
	}

	if got := rec.Header().Get("Access-Control-Max-Age"); got != "600" {
		t.Fatalf("Max-Age = %q, want %q", got, "600")
	}
}

func TestCORSMiddlewareSimpleRequest(t *testing.T) {
	app := New()
	app.Use(CORS(CORSOptions{
		AllowOrigins:  []string{"https://example.com"},
		ExposeHeaders: []string{"X-Trace-ID"},
	}))
	app.Get("/data", func(c *Context) error {
		c.SetHeader("X-Trace-ID", "trace")
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/data", nil)
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
		t.Fatalf("Allow-Origin = %q, want %q", got, "https://example.com")
	}

	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "X-Trace-ID" {
		t.Fatalf("Expose-Headers = %q, want %q", got, "X-Trace-ID")
	}
}

func TestCORSCredentialsWithWildcardPanics(t *testing.T) {
	cases := map[string][]string{
		"nil":            nil,
		"wildcard":       {"*"},
		"mixed wildcard": {"https://a.com", "*"},
	}
	for name, origins := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected CORS to panic")
				}
			}()
			CORS(CORSOptions{AllowOrigins: origins, AllowCredentials: true})
		})
	}
}

func TestCORSVaryForExplicitOrigins(t *testing.T) {
	newApp := func(origins []string) *App {
		app := New()
		app.Use(CORS(CORSOptions{AllowOrigins: origins}))
		app.Get("/data", func(c *Context) error { return c.Text(http.StatusOK, "ok") })
		return app
	}

	for _, origin := range []string{"", "https://evil.com", "https://a.com"} {
		for _, method := range []string{http.MethodGet, http.MethodOptions} {
			req := httptest.NewRequest(method, "/data", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			if method == http.MethodOptions {
				req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			}
			rec := httptest.NewRecorder()
			newApp([]string{"https://a.com"}).ServeHTTP(rec, req)
			if got := rec.Header().Values("Vary"); len(got) != 1 || got[0] != "Origin" {
				t.Fatalf("%s origin=%q: Vary = %q, want [Origin]", method, origin, got)
			}
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/data", nil)
	req.Header.Set("Origin", "https://a.com")
	rec := httptest.NewRecorder()
	newApp([]string{"*"}).ServeHTTP(rec, req)
	if got := rec.Header().Values("Vary"); len(got) != 0 {
		t.Fatalf("wildcard Vary = %q, want empty", got)
	}
}

func TestBodyLimitMiddleware(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	app := New()
	app.Use(BodyLimit(8))
	app.Post("/limited", func(c *Context) error {
		var in payload
		if err := c.BindJSON(&in); err != nil {
			return err
		}
		return c.Text(http.StatusOK, in.Name)
	})

	req := httptest.NewRequest(http.MethodPost, "/limited", strings.NewReader(`{"name":"this-is-too-large"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", got, http.StatusRequestEntityTooLarge)
	}
}

func TestTimeoutMiddleware(t *testing.T) {
	app := New()
	app.Use(Timeout(10 * time.Millisecond))
	app.Get("/timeout", func(c *Context) error {
		<-c.Request.Context().Done()
		return c.Request.Context().Err()
	})

	req := httptest.NewRequest(http.MethodGet, "/timeout", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", got, http.StatusGatewayTimeout)
	}
}

func TestTimeoutMiddlewarePassesFastHandler(t *testing.T) {
	app := New()
	app.Use(Timeout(time.Second))
	app.Get("/ok", func(c *Context) error {
		_, err := io.WriteString(c.Writer, "ok")
		if err != nil {
			return err
		}
		return nil
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Body.String(); got != "ok" {
		t.Fatalf("body = %q, want %q", got, "ok")
	}
}

func TestRecoverLogsPanic(t *testing.T) {
	var logs bytes.Buffer
	oldWriter := log.Writer()
	oldFlags := log.Flags()
	log.SetOutput(&logs)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	})

	app := New()
	app.Use(Recover())
	app.Get("/boom", func(c *Context) error {
		panic("secret-value")
	})

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if got := rec.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Internal Server Error") || strings.Contains(body, "secret-value") {
		t.Fatalf("body = %q, want generic message without panic value", body)
	}
	out := logs.String()
	if !strings.Contains(out, "secret-value") || !strings.Contains(out, "goroutine ") {
		t.Fatalf("log = %q, want panic value and stack trace", out)
	}
}

func TestRecoverRepanicsAbortHandler(t *testing.T) {
	app := New()
	app.Use(Recover())
	app.Get("/abort", func(c *Context) error {
		panic(http.ErrAbortHandler)
	})

	var got any
	func() {
		defer func() { got = recover() }()
		app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/abort", nil))
	}()

	if got != http.ErrAbortHandler {
		t.Fatalf("recovered %v, want http.ErrAbortHandler", got)
	}
}
