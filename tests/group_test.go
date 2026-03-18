package tests

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	. "github.com/SVGamage/Fuse"
)

func TestGroupNestedRouting(t *testing.T) {
	app := New()
	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/users/{id}", func(c *Context) error {
		return c.Text(http.StatusOK, c.Param("id"))
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/99", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Body.String(); got != "99" {
		t.Fatalf("body = %q, want %q", got, "99")
	}
}

func TestGroupMiddlewareOrderAppThenGroupThenHandler(t *testing.T) {
	app := New()

	order := make([]string, 0, 7)
	app.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			order = append(order, "app-before")
			err := next(c)
			order = append(order, "app-after")
			return err
		}
	})

	api := app.Group("/api", func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			order = append(order, "group-before")
			err := next(c)
			order = append(order, "group-after")
			return err
		}
	})

	v1 := api.Group("/v1", func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			order = append(order, "nested-before")
			err := next(c)
			order = append(order, "nested-after")
			return err
		}
	})

	v1.Get("/users", func(c *Context) error {
		order = append(order, "handler")
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	rec := httptest.NewRecorder()

	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	want := []string{"app-before", "group-before", "nested-before", "handler", "nested-after", "group-after", "app-after"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestPathJoiningNormalizesSingleSlash(t *testing.T) {
	app := New()
	api := app.Group("api/")
	api.Get("users", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestStrictSlashDisabledTrimsRouteTrailingSlash(t *testing.T) {
	app := New()
	app.Group("/api/").Get("/users/", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestStrictSlashEnabledPreservesRouteTrailingSlash(t *testing.T) {
	app := New()
	app.StrictSlash(true)
	app.Group("/api/").Get("/users/", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/users/", nil)
	rec2 := httptest.NewRecorder()
	app.ServeHTTP(rec2, req2)

	if got := rec2.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}
