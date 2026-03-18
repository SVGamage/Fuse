package tests

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/SVGamage/Fuse"
)

func TestBindJSONValid(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"fuse"}`))
	req.Header.Set("Content-Type", "application/json")
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}

	var got payload
	if err := ctx.BindJSON(&got); err != nil {
		t.Fatalf("BindJSON() error = %v", err)
	}

	if got.Name != "fuse" {
		t.Fatalf("Name = %q, want %q", got.Name, "fuse")
	}
}

func TestBindJSONInvalid(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":`))
	req.Header.Set("Content-Type", "application/json")
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}

	var got payload
	if err := ctx.BindJSON(&got); err == nil {
		t.Fatal("BindJSON() error = nil, want non-nil")
	}
}

func TestBindJSONContentTypeCheck(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"fuse"}`))
	req.Header.Set("Content-Type", "text/plain")
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}

	var got payload
	err := ctx.BindJSON(&got)
	if err == nil {
		t.Fatal("BindJSON() error = nil, want non-nil")
	}

	if !strings.Contains(err.Error(), "application/json") {
		t.Fatalf("BindJSON() error = %q, want content-type hint", err.Error())
	}
}

func TestBindJSONUnknownFieldsDefaultAllowed(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"fuse","extra":"ok"}`))
	req.Header.Set("Content-Type", "application/json")
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}

	var got payload
	if err := ctx.BindJSON(&got); err != nil {
		t.Fatalf("BindJSON() error = %v", err)
	}

	if got.Name != "fuse" {
		t.Fatalf("Name = %q, want %q", got.Name, "fuse")
	}
}

func TestBindJSONUnknownFieldsDisallowed(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"fuse","extra":"nope"}`))
	req.Header.Set("Content-Type", "application/json")
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}
	ctx.DisallowUnknownJSONFields(true)

	var got payload
	err := ctx.BindJSON(&got)
	if err == nil {
		t.Fatal("BindJSON() error = nil, want non-nil")
	}

	if !strings.HasPrefix(err.Error(), "json: unknown field ") {
		t.Fatalf("BindJSON() error = %q, want unknown field error", err.Error())
	}
}

func TestBindForm(t *testing.T) {
	body := strings.NewReader("name=fuse&mode=test")
	req := httptest.NewRequest(http.MethodPost, "/", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}

	form, err := ctx.BindForm()
	if err != nil {
		t.Fatalf("BindForm() error = %v", err)
	}

	if got := form.Get("name"); got != "fuse" {
		t.Fatalf("name = %q, want %q", got, "fuse")
	}
}

func TestParseMultipartFormAndFormFile(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "hello.txt")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}

	if _, err := part.Write([]byte("hello")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ctx := &Context{Request: req, Writer: httptest.NewRecorder()}

	if err := ctx.ParseMultipartForm(1024); err != nil {
		t.Fatalf("ParseMultipartForm() error = %v", err)
	}

	file, header, err := ctx.FormFile("file")
	if err != nil {
		t.Fatalf("FormFile() error = %v", err)
	}
	defer file.Close()

	if header.Filename != "hello.txt" {
		t.Fatalf("filename = %q, want %q", header.Filename, "hello.txt")
	}

	content, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}

	if string(content) != "hello" {
		t.Fatalf("file content = %q, want %q", string(content), "hello")
	}
}

func TestLimitBodyOversizedReturns413(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	app := New()
	app.Post("/limited", func(c *Context) error {
		if err := c.LimitBody(8); err != nil {
			return err
		}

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
