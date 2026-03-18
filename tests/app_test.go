package tests

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	. "github.com/SVGamage/Fuse"
)

func TestRouteMethods(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		register func(*App, HandlerFunc)
	}{
		{
			name:   "GET",
			method: http.MethodGet,
			register: func(a *App, h HandlerFunc) {
				a.Get("/resource", h)
			},
		},
		{
			name:   "POST",
			method: http.MethodPost,
			register: func(a *App, h HandlerFunc) {
				a.Post("/resource", h)
			},
		},
		{
			name:   "PUT",
			method: http.MethodPut,
			register: func(a *App, h HandlerFunc) {
				a.Put("/resource", h)
			},
		},
		{
			name:   "PATCH",
			method: http.MethodPatch,
			register: func(a *App, h HandlerFunc) {
				a.Patch("/resource", h)
			},
		},
		{
			name:   "DELETE",
			method: http.MethodDelete,
			register: func(a *App, h HandlerFunc) {
				a.Delete("/resource", h)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := New()
			tt.register(app, func(c *Context) error {
				return c.Text(http.StatusOK, tt.method)
			})

			req := httptest.NewRequest(tt.method, "/resource", nil)
			rec := httptest.NewRecorder()

			app.ServeHTTP(rec, req)

			if got := rec.Code; got != http.StatusOK {
				t.Fatalf("status = %d, want %d", got, http.StatusOK)
			}

			if got := rec.Body.String(); got != tt.method {
				t.Fatalf("body = %q, want %q", got, tt.method)
			}
		})
	}
}

func TestAllRouteMethods(t *testing.T) {
	app := New()
	app.All("/all", func(c *Context) error {
		return c.Text(http.StatusOK, c.Request.Method)
	})

	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/all", nil)
			rec := httptest.NewRecorder()

			app.ServeHTTP(rec, req)

			if got := rec.Code; got != http.StatusOK {
				t.Fatalf("status = %d, want %d", got, http.StatusOK)
			}

			if got := rec.Body.String(); got != method {
				t.Fatalf("body = %q, want %q", got, method)
			}
		})
	}
}

func TestPathParamThroughContext(t *testing.T) {
	app := New()
	app.Get("/users/{id}", func(c *Context) error {
		return c.Text(http.StatusOK, c.Param("id"))
	})

	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Body.String(); got != "42" {
		t.Fatalf("body = %q, want %q", got, "42")
	}
}

func TestMiddlewareOrderGlobalBeforeHandler(t *testing.T) {
	app := New()

	order := make([]string, 0, 5)
	app.Use(
		func(next HandlerFunc) HandlerFunc {
			return func(c *Context) error {
				order = append(order, "mw1-before")
				err := next(c)
				order = append(order, "mw1-after")
				return err
			}
		},
		func(next HandlerFunc) HandlerFunc {
			return func(c *Context) error {
				order = append(order, "mw2-before")
				err := next(c)
				order = append(order, "mw2-after")
				return err
			}
		},
	)

	app.Get("/order", func(c *Context) error {
		order = append(order, "handler")
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/order", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	want := []string{"mw1-before", "mw2-before", "handler", "mw2-after", "mw1-after"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestOnErrorCustomHandler(t *testing.T) {
	app := New()
	app.OnError(func(c *Context, err error) {
		_ = c.Text(http.StatusTeapot, "custom:"+err.Error())
	})

	app.Get("/err", func(c *Context) error {
		return errors.New("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/err", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", got, http.StatusTeapot)
	}

	if got := rec.Body.String(); got != "custom:boom" {
		t.Fatalf("body = %q, want %q", got, "custom:boom")
	}
}

func TestDefaultOnErrorKnownHTTPError(t *testing.T) {
	app := New()
	app.Get("/bad", func(c *Context) error {
		return NewHTTPError(http.StatusBadRequest, "bad request")
	})

	req := httptest.NewRequest(http.MethodGet, "/bad", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", got, http.StatusBadRequest)
	}

	if got := rec.Body.String(); got != "bad request" {
		t.Fatalf("body = %q, want %q", got, "bad request")
	}
}

func TestDefaultOnErrorUnknownJSONFallback(t *testing.T) {
	app := New()
	app.Get("/panic-like", func(c *Context) error {
		return errors.New("unexpected")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic-like", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", got, "application/json")
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if got := body["error"]; got != http.StatusText(http.StatusInternalServerError) {
		t.Fatalf("error = %q, want %q", got, http.StatusText(http.StatusInternalServerError))
	}
}

func TestRecoverMiddleware(t *testing.T) {
	app := New()
	app.Use(Recover())

	app.Get("/panic", func(c *Context) error {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}
}

func TestNotFoundDefault(t *testing.T) {
	app := New()

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}

	if got := rec.Body.String(); got != http.StatusText(http.StatusNotFound) {
		t.Fatalf("body = %q, want %q", got, http.StatusText(http.StatusNotFound))
	}
}

func TestNotFoundCustom(t *testing.T) {
	app := New()
	app.NotFound(func(c *Context) error {
		return c.Text(http.StatusNotFound, "custom not found")
	})

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}

	if got := rec.Body.String(); got != "custom not found" {
		t.Fatalf("body = %q, want %q", got, "custom not found")
	}
}
