package tests

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	. "github.com/SVGamage/Fuse"
)

func TestE2EHappyPath(t *testing.T) {
	type createUserRequest struct {
		Name string `json:"name"`
	}

	app := New()
	app.Use(RequestID())
	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Post("/users", func(c *Context) error {
		var in createUserRequest
		if err := c.BindJSON(&in); err != nil {
			return err
		}

		if in.Name == "" {
			return NewHTTPError(http.StatusBadRequest, "name is required")
		}

		c.SetHeader("X-User", in.Name)
		return c.JSON(http.StatusCreated, map[string]string{"name": in.Name})
	})

	req, err := http.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{"name":"Ada"}`))
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	rec := app.Test(req)

	if got := rec.Code; got != http.StatusCreated {
		t.Fatalf("status = %d, want %d", got, http.StatusCreated)
	}

	if got := rec.Header().Get(RequestIDHeader); got == "" {
		t.Fatal("missing request id header")
	}

	if got := rec.Header().Get("X-User"); got != "Ada" {
		t.Fatalf("X-User = %q, want %q", got, "Ada")
	}

	if got := rec.Body.String(); !strings.Contains(got, `"name":"Ada"`) {
		t.Fatalf("body = %q, expected JSON payload", got)
	}
}

func TestE2ECommonFailures(t *testing.T) {
	t.Run("NotFound", func(t *testing.T) {
		app := New()
		rec := app.TestPath(http.MethodGet, "/missing", nil)

		if got := rec.Code; got != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
		}
	})

	t.Run("UnsupportedMediaType", func(t *testing.T) {
		type payload struct {
			Name string `json:"name"`
		}

		app := New()
		app.Post("/users", func(c *Context) error {
			var in payload
			return c.BindJSON(&in)
		})

		req, err := http.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"Ada"}`))
		if err != nil {
			t.Fatalf("NewRequest() error = %v", err)
		}
		req.Header.Set("Content-Type", "text/plain")
		rec := app.Test(req)

		if got := rec.Code; got != http.StatusUnsupportedMediaType {
			t.Fatalf("status = %d, want %d", got, http.StatusUnsupportedMediaType)
		}
	})

	t.Run("BodyTooLarge", func(t *testing.T) {
		type payload struct {
			Name string `json:"name"`
		}

		app := New()
		app.Use(BodyLimit(8))
		app.Post("/users", func(c *Context) error {
			var in payload
			return c.BindJSON(&in)
		})

		req, err := http.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"this-is-too-large"}`))
		if err != nil {
			t.Fatalf("NewRequest() error = %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := app.Test(req)

		if got := rec.Code; got != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want %d", got, http.StatusRequestEntityTooLarge)
		}
	})

	t.Run("Timeout", func(t *testing.T) {
		app := New()
		app.Use(Timeout(10 * time.Millisecond))
		app.Get("/slow", func(c *Context) error {
			<-c.Request.Context().Done()
			return c.Request.Context().Err()
		})

		rec := app.TestPath(http.MethodGet, "/slow", nil)
		if got := rec.Code; got != http.StatusGatewayTimeout {
			t.Fatalf("status = %d, want %d", got, http.StatusGatewayTimeout)
		}
	})

	t.Run("InternalServerError", func(t *testing.T) {
		app := New()
		app.Get("/boom", func(c *Context) error {
			return errors.New("boom")
		})

		rec := app.TestPath(http.MethodGet, "/boom", nil)
		if got := rec.Code; got != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
		}
	})
}
