package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/SVGamage/Fuse"
)

func BenchmarkRoutingStaticGET(b *testing.B) {
	app := New()
	app.Get("/health", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
	}
}

func BenchmarkRoutingPathParamGET(b *testing.B) {
	app := New()
	app.Get("/users/{id}", func(c *Context) error {
		return c.Text(http.StatusOK, c.Param("id"))
	})

	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
	}
}

func BenchmarkMiddlewareOverhead(b *testing.B) {
	noOp := func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			return next(c)
		}
	}

	app := New()
	app.Use(noOp, noOp, noOp, noOp)
	app.Get("/m", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/m", nil)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
	}
}
