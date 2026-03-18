package tests

import (
	"net/http"
	"strings"
	"testing"

	. "github.com/SVGamage/Fuse"
)

func TestAppTestHelper(t *testing.T) {
	app := New()
	app.Get("/health", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	req, err := http.NewRequest(http.MethodGet, "/health", nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}

	rec := app.Test(req)
	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Body.String(); got != "ok" {
		t.Fatalf("body = %q, want %q", got, "ok")
	}
}

func TestAppTestPathHelper(t *testing.T) {
	app := New()
	app.Post("/echo", func(c *Context) error {
		return c.Text(http.StatusCreated, c.Query("v"))
	})

	rec := app.TestPath(http.MethodPost, "/echo?v=fuse", strings.NewReader("ignored"))
	if got := rec.Code; got != http.StatusCreated {
		t.Fatalf("status = %d, want %d", got, http.StatusCreated)
	}

	if got := rec.Body.String(); got != "fuse" {
		t.Fatalf("body = %q, want %q", got, "fuse")
	}
}
