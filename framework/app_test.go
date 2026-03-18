package framework

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
