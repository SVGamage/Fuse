package tests

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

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

func TestInternalErrorsStay500(t *testing.T) {
	app := New()
	app.Get("/wrapped-eof", func(c *Context) error {
		return fmt.Errorf("db: %w", io.EOF)
	})
	app.Get("/raw-json", func(c *Context) error {
		var v struct{}
		return json.Unmarshal([]byte(`{"a"`), &v)
	})

	for _, path := range []string{"/wrapped-eof", "/raw-json"} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("%s status = %d, want 500", path, rec.Code)
		}

		if got := strings.TrimSpace(rec.Body.String()); got != "Internal Server Error" {
			t.Fatalf("%s body = %q, want %q", path, got, "Internal Server Error")
		}
	}
}

func TestBindingStatuses(t *testing.T) {
	app := New()
	app.Post("/json", func(c *Context) error {
		if err := c.LimitBody(40); err != nil {
			return err
		}

		var in struct{ At time.Time }
		return c.BindJSON(&in)
	})
	app.Post("/json-value", func(c *Context) error {
		var in struct{}
		return c.BindJSON(in)
	})
	app.Post("/multipart", func(c *Context) error {
		return c.ParseMultipartForm(1024)
	})
	app.Post("/file", func(c *Context) error {
		_, _, err := c.FormFile("x")
		return err
	})
	app.Post("/form", func(c *Context) error {
		_, err := c.BindForm()
		return err
	})

	multipartType := "multipart/form-data; boundary=b"
	tests := []struct {
		name        string
		path        string
		contentType string
		body        string
		want        int
	}{
		{"json empty", "/json", "application/json", "", 400},
		{"json truncated", "/json", "application/json", `{"At"`, 400},
		{"json wrong type", "/json", "application/json", `{"At":"nope"}`, 400},
		{"json two values", "/json", "application/json", `{} {}`, 400},
		{"json too large", "/json", "application/json", "{}" + strings.Repeat(" ", 100), 413},
		{"json content type", "/json", "text/plain", `{}`, 415},
		{"json non-pointer", "/json-value", "application/json", `{}`, 500},
		{"multipart truncated", "/multipart", multipartType, "--b\r\ntrunc", 400},
		{"multipart wrong type", "/multipart", "text/plain", "x", 400},
		{"missing file", "/file", multipartType, "--b--\r\n", 400},
		{"form bad escape", "/form", "application/x-www-form-urlencoded", "a=%zz", 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			app.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d (body %q)", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestBindJSONNilBody(t *testing.T) {
	for _, limit := range []bool{false, true} {
		app := New()
		app.Post("/j", func(c *Context) error {
			if limit {
				if err := c.LimitBody(10); err != nil {
					return err
				}
			}

			var in struct{}
			return c.BindJSON(&in)
		})

		req, err := http.NewRequest(http.MethodPost, "/j", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		app.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("limit=%v status = %d, want 400", limit, rec.Code)
		}
	}
}

func TestBindingErrorUnwraps(t *testing.T) {
	newCtx := func(contentType, body string) *Context {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		return &Context{Request: req, Writer: httptest.NewRecorder()}
	}

	var dst struct{}
	err := newCtx("application/json", `{x}`).BindJSON(&dst)
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("BindJSON() error = %v, want *json.SyntaxError in chain", err)
	}

	_, _, err = newCtx("multipart/form-data; boundary=b", "--b--\r\n").FormFile("x")
	if !errors.Is(err, http.ErrMissingFile) {
		t.Fatalf("FormFile() error = %v, want http.ErrMissingFile in chain", err)
	}

	err = newCtx("text/plain", `{}`).BindJSON(&dst)
	var coder interface {
		error
		StatusCode() int
	}
	if !errors.As(err, &coder) || coder.StatusCode() != http.StatusUnsupportedMediaType {
		t.Fatalf("BindJSON() error = %v, want status coder with 415", err)
	}
}

// A network failure while reading the body is not the client's data being
// wrong, and its text holds socket addresses.
func TestBindJSONReadTimeoutStaysGeneric(t *testing.T) {
	app := New()
	app.Post("/", func(c *Context) error {
		var dst map[string]any
		return c.BindJSON(&dst)
	})

	srv := httptest.NewUnstartedServer(app)
	srv.Config.ReadTimeout = 250 * time.Millisecond
	srv.Start()
	defer srv.Close()

	conn, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	// The body stops short of its Content-Length, so the server's read stalls.
	_, err = io.WriteString(conn, "POST / HTTP/1.1\r\nHost: example.com\r\n"+
		"Content-Type: application/json\r\nContent-Length: 100\r\n\r\n{\"a\":")
	if err != nil {
		t.Fatal(err)
	}

	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	if res.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", res.StatusCode)
	}
	if got := string(body); got != "Internal Server Error" {
		t.Errorf("body = %q, want the generic message", got)
	}
	if strings.Contains(string(body), "127.0.0.1") {
		t.Errorf("body exposes an address: %q", body)
	}
}

// failingBody returns data, then err.
type failingBody struct {
	data io.Reader
	err  error
}

func (b *failingBody) Read(p []byte) (int, error) {
	n, err := b.data.Read(p)
	if err == io.EOF {
		err = b.err
	}
	return n, err
}

func (b *failingBody) Close() error { return nil }

// Read failures must survive BindJSON on the first decode and on the check for
// extra content after a complete value.
func TestBindJSONReadFailuresPassThrough(t *testing.T) {
	netErr := &net.OpError{Op: "read", Net: "tcp", Err: os.ErrDeadlineExceeded}

	for _, tc := range []struct {
		name string
		data string
		err  error
		code int
	}{
		{"deadline on first decode", "", context.DeadlineExceeded, http.StatusGatewayTimeout},
		{"deadline after value", "{}", context.DeadlineExceeded, http.StatusGatewayTimeout},
		{"canceled after value", "{}", context.Canceled, http.StatusInternalServerError},
		{"network error on first decode", "", netErr, http.StatusInternalServerError},
		{"network error after value", "{}", netErr, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bindErr error
			app := New()
			app.Use(Timeout(time.Minute))
			app.Post("/", func(c *Context) error {
				var dst map[string]any
				bindErr = c.BindJSON(&dst)
				return bindErr
			})

			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.Header.Set("Content-Type", "application/json")
			req.Body = &failingBody{data: strings.NewReader(tc.data), err: tc.err}
			rec := app.Test(req)

			if rec.Code != tc.code {
				t.Errorf("status = %d, want %d", rec.Code, tc.code)
			}
			if got, want := rec.Body.String(), http.StatusText(tc.code); got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
			if !errors.Is(bindErr, tc.err) {
				t.Errorf("BindJSON error = %v, want it to match %v", bindErr, tc.err)
			}
		})
	}
}

func TestBindJSONExtraContentStays400(t *testing.T) {
	for _, body := range []string{`{} {}`, `{} 1`, `{} {"a":1}`, `{} x`, `{} {`} {
		app := New()
		app.Post("/", func(c *Context) error {
			var dst map[string]any
			return c.BindJSON(&dst)
		})

		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := app.Test(req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", body, rec.Code)
		}
		if got, want := rec.Body.String(), "framework: request body must contain only one JSON value"; got != want {
			t.Errorf("%s: body = %q, want %q", body, got, want)
		}
	}
}

// urlText decodes with url.Parse, as custom URL types usually do.
type urlText struct{ *url.URL }

func (u *urlText) UnmarshalText(b []byte) (err error) {
	u.URL, err = url.Parse(string(b))
	return err
}

// Some parse errors in net and net/url also satisfy net.Error. They describe
// the client's data, so they stay 400.
func TestBindJSONParseErrorsAreNotNetworkErrors(t *testing.T) {
	for name, dst := range map[string]any{
		"net.IP": new(net.IP),
		"url":    new(urlText),
	} {
		app := New()
		app.Post("/", func(c *Context) error { return c.BindJSON(dst) })

		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`"http://[bad"`))
		req.Header.Set("Content-Type", "application/json")
		if rec := app.Test(req); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, rec.Code)
		}
	}
}
