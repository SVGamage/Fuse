package framework

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContextParam(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	req.SetPathValue("id", "42")

	c := &Context{Request: req, Writer: httptest.NewRecorder()}

	if got := c.Param("id"); got != "42" {
		t.Fatalf("Param() = %q, want %q", got, "42")
	}
}

func TestContextQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/search?q=go", nil)
	c := &Context{Request: req, Writer: httptest.NewRecorder()}

	if got := c.Query("q"); got != "go" {
		t.Fatalf("Query() = %q, want %q", got, "go")
	}
}

func TestContextHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Test", "value")

	c := &Context{Request: req, Writer: httptest.NewRecorder()}

	if got := c.Header("X-Test"); got != "value" {
		t.Fatalf("Header() = %q, want %q", got, "value")
	}
}

func TestContextSetHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	c := &Context{Writer: rec, Request: httptest.NewRequest(http.MethodGet, "/", nil)}

	c.SetHeader("X-Response", "ok")

	if got := rec.Header().Get("X-Response"); got != "ok" {
		t.Fatalf("SetHeader() set %q, want %q", got, "ok")
	}
}

func TestContextStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	c := &Context{Writer: rec, Request: httptest.NewRequest(http.MethodGet, "/", nil)}

	c.Status(http.StatusCreated)

	if got := rec.Code; got != http.StatusCreated {
		t.Fatalf("rec.Code = %d, want %d", got, http.StatusCreated)
	}

	if !c.statusWritten {
		t.Fatal("statusWritten = false, want true")
	}

	if c.statusCode != http.StatusCreated {
		t.Fatalf("statusCode = %d, want %d", c.statusCode, http.StatusCreated)
	}
}

func TestContextText(t *testing.T) {
	rec := httptest.NewRecorder()
	c := &Context{Writer: rec, Request: httptest.NewRequest(http.MethodGet, "/", nil)}

	err := c.Text(http.StatusAccepted, "hello")
	if err != nil {
		t.Fatalf("Text() error = %v", err)
	}

	if got := rec.Code; got != http.StatusAccepted {
		t.Fatalf("rec.Code = %d, want %d", got, http.StatusAccepted)
	}

	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", got, "text/plain; charset=utf-8")
	}

	if got := rec.Body.String(); got != "hello" {
		t.Fatalf("body = %q, want %q", got, "hello")
	}
}

func TestContextJSON(t *testing.T) {
	type payload struct {
		OK bool `json:"ok"`
	}

	rec := httptest.NewRecorder()
	c := &Context{Writer: rec, Request: httptest.NewRequest(http.MethodGet, "/", nil)}

	err := c.JSON(http.StatusOK, payload{OK: true})
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("rec.Code = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", got, "application/json")
	}

	var decoded payload
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if !decoded.OK {
		t.Fatal("decoded.OK = false, want true")
	}
}

func TestContextHTML(t *testing.T) {
	rec := httptest.NewRecorder()
	c := &Context{Writer: rec, Request: httptest.NewRequest(http.MethodGet, "/", nil)}

	err := c.HTML(http.StatusOK, "<h1>Hello</h1>")
	if err != nil {
		t.Fatalf("HTML() error = %v", err)
	}

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("rec.Code = %d, want %d", got, http.StatusOK)
	}

	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", got, "text/html; charset=utf-8")
	}

	if got := rec.Body.String(); got != "<h1>Hello</h1>" {
		t.Fatalf("body = %q, want %q", got, "<h1>Hello</h1>")
	}
}

func TestContextRedirect(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/old", nil)
	c := &Context{Writer: rec, Request: req}

	err := c.Redirect(http.StatusFound, "/new")
	if err != nil {
		t.Fatalf("Redirect() error = %v", err)
	}

	if got := rec.Code; got != http.StatusFound {
		t.Fatalf("rec.Code = %d, want %d", got, http.StatusFound)
	}

	if got := rec.Header().Get("Location"); got != "/new" {
		t.Fatalf("Location = %q, want %q", got, "/new")
	}

	if !c.statusWritten {
		t.Fatal("statusWritten = false, want true")
	}

	if c.statusCode != http.StatusFound {
		t.Fatalf("statusCode = %d, want %d", c.statusCode, http.StatusFound)
	}
}
