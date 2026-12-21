package tests

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	. "github.com/SVGamage/Fuse"
)

func okHandler(body string) HandlerFunc {
	return func(c *Context) error { return c.Text(http.StatusOK, body) }
}

func TestRootIsExact(t *testing.T) {
	app := New()
	app.Get("/", okHandler("home"))

	if rec := app.TestPath(http.MethodGet, "/", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	if rec := app.TestPath(http.MethodGet, "/nope", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /nope = %d, want 404", rec.Code)
	}

	app.Get("/{path...}", okHandler("catch"))

	rec := app.TestPath(http.MethodGet, "/nope/x", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "catch" {
		t.Fatalf("GET /nope/x = %d %q, want 200 catch", rec.Code, rec.Body.String())
	}
	rec = app.TestPath(http.MethodGet, "/", nil)
	if rec.Body.String() != "home" {
		t.Fatalf("GET / body = %q, want home", rec.Body.String())
	}
}

func TestMethodNotAllowed(t *testing.T) {
	app := New()
	app.Get("/u", okHandler("u"))

	rec := app.TestPath(http.MethodPost, "/u", nil)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Body.String(); got != "Method Not Allowed" {
		t.Fatalf("body = %q, want %q", got, "Method Not Allowed")
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Fatalf("Allow = %q, want %q", got, "GET, HEAD")
	}
}

func TestMethodNotAllowedUsesOnError(t *testing.T) {
	app := New()
	app.Get("/u", okHandler("u"))

	var got error
	notFoundCalled := false
	app.OnError(func(c *Context, err error) {
		got = err
		_ = c.Text(http.StatusMethodNotAllowed, "custom")
	})
	app.NotFound(func(c *Context) error {
		notFoundCalled = true
		return nil
	})

	rec := app.TestPath(http.MethodPost, "/u", nil)

	var he *HTTPError
	if !errors.As(got, &he) || he.Code != http.StatusMethodNotAllowed {
		t.Fatalf("OnError got %v, want *HTTPError 405", got)
	}
	if notFoundCalled {
		t.Fatal("NotFound was called for a 405")
	}
	if rec.Body.String() != "custom" {
		t.Fatalf("body = %q, want custom", rec.Body.String())
	}
}

func TestGlobalMiddlewareAlwaysRuns(t *testing.T) {
	app := New()
	app.Get("/u", okHandler("u"))
	app.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			c.SetHeader("X-G", "1")
			return next(c)
		}
	})

	for _, tc := range []struct {
		method, path string
		code         int
	}{
		{http.MethodGet, "/u", http.StatusOK},
		{http.MethodGet, "/no", http.StatusNotFound},
		{http.MethodPost, "/u", http.StatusMethodNotAllowed},
	} {
		rec := app.TestPath(tc.method, tc.path, nil)
		if rec.Code != tc.code {
			t.Fatalf("%s %s = %d, want %d", tc.method, tc.path, rec.Code, tc.code)
		}
		if rec.Header().Get("X-G") != "1" {
			t.Fatalf("%s %s: X-G header missing", tc.method, tc.path)
		}
	}
}

func TestGlobalMiddlewareCanShortCircuit(t *testing.T) {
	app := New()
	app.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error { return NewHTTPError(http.StatusUnauthorized, "no") }
	})

	if rec := app.TestPath(http.MethodGet, "/no", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestCORSPreflightOnGetRoute(t *testing.T) {
	app := New()
	app.Use(CORS(CORSOptions{}))
	app.Get("/u", okHandler("u"))

	req := httptest.NewRequest(http.MethodOptions, "/u", nil)
	req.Header.Set("Origin", "http://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := app.Test(req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Allow-Origin = %q, want *", got)
	}
}

func TestParamAfterNext(t *testing.T) {
	app := New()
	var seen string
	app.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			err := next(c)
			seen = c.Param("id")
			return err
		}
	})
	app.Use(Timeout(time.Second))
	app.Get("/u/{id}", func(c *Context) error { return c.Text(http.StatusOK, c.Param("id")) })

	rec := app.TestPath(http.MethodGet, "/u/7", nil)

	if rec.Body.String() != "7" || seen != "7" {
		t.Fatalf("body = %q, param after next = %q, want 7 and 7", rec.Body.String(), seen)
	}
}

func TestConcurrentRequests(t *testing.T) {
	app := New()
	app.Use(RequestID(), Timeout(time.Second))
	app.Get("/u/{id}", func(c *Context) error { return c.Text(http.StatusOK, c.Param("id")) })

	var wg sync.WaitGroup
	errs := make(chan string, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := fmt.Sprint(i)
			rec := app.TestPath(http.MethodGet, "/u/"+id, nil)
			if rec.Body.String() != id {
				errs <- fmt.Sprintf("request %s got body %q", id, rec.Body.String())
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

func TestCleanPathRedirect(t *testing.T) {
	app := New()
	app.Get("/u", okHandler("u"))

	req := httptest.NewRequest(http.MethodGet, "http://h//u?q=1", nil)
	rec := app.Test(req)

	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want 307", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/u?q=1" {
		t.Fatalf("Location = %q, want /u?q=1", got)
	}
}

func TestStrictSlashExact(t *testing.T) {
	app := New()
	app.StrictSlash(true)
	app.Get("/a/", okHandler("a"))
	app.Get("/files/{path...}", okHandler("f"))

	for path, want := range map[string]int{
		"/a/":       http.StatusOK,
		"/files/x/": http.StatusOK,
		"/a":        http.StatusNotFound,
		"/a/b":      http.StatusNotFound,
		"/a/b/":     http.StatusNotFound,
		"/files":    http.StatusNotFound,
	} {
		if rec := app.TestPath(http.MethodGet, path, nil); rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
	}
}

func TestStrictSlashNoFalse405(t *testing.T) {
	app := New()
	app.StrictSlash(true)
	app.Get("/a/", okHandler("a"))
	app.Get("/files/{path...}", okHandler("f"))

	for _, path := range []string{"/a", "/files"} {
		if rec := app.TestPath(http.MethodPost, path, nil); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404", path, rec.Code)
		}
	}
}

func TestStrictSlashFiltersAllow(t *testing.T) {
	app := New()
	app.StrictSlash(true)
	app.Post("/m", okHandler("m"))
	app.Get("/m/", okHandler("m"))

	rec := app.TestPath(http.MethodDelete, "/m", nil)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "POST" {
		t.Fatalf("Allow = %q, want POST", got)
	}
}

func TestStrictSlashKeepsCleaningRedirect(t *testing.T) {
	app := New()
	app.StrictSlash(true)
	app.Get("/a/", okHandler("a"))

	rec := app.TestPath(http.MethodGet, "/a/.", nil)
	if rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != "/a/" {
		t.Fatalf("GET /a/. = %d Location %q, want 307 /a/", rec.Code, rec.Header().Get("Location"))
	}

	for _, path := range []string{"/a", "/a?q=1"} {
		if rec := app.TestPath(http.MethodGet, path, nil); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, rec.Code)
		}
	}
}
