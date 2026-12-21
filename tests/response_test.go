package tests

import (
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	. "github.com/SVGamage/Fuse"
)

func newResponseTestClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Second}
}

func TestRawWriteThenError(t *testing.T) {
	app := New()
	app.Get("/", func(c *Context) error {
		_, _ = c.Writer.Write([]byte("partial"))
		return errors.New("boom")
	})

	rec := app.TestPath(http.MethodGet, "/", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != "partial" {
		t.Fatalf("body = %q, want %q", got, "partial")
	}
}

func TestPanicAfterPartialWrite(t *testing.T) {
	app := New()
	app.Use(Recover())
	app.Get("/", func(c *Context) error {
		_, _ = c.Writer.Write([]byte("partial"))
		panic("boom")
	})

	rec := app.TestPath(http.MethodGet, "/", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != "partial" {
		t.Fatalf("body = %q, want %q", got, "partial")
	}
}

func TestInformationalStatusIsNotFinal(t *testing.T) {
	app := New()
	app.Get("/", func(c *Context) error {
		c.Status(http.StatusEarlyHints)
		return NewHTTPError(http.StatusTeapot, "tea")
	})
	srv := httptest.NewServer(app)
	defer srv.Close()

	resp, err := newResponseTestClient().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusTeapot {
		t.Fatalf("status = %d, want 418", resp.StatusCode)
	}
}

func TestFlushStreams(t *testing.T) {
	release := make(chan struct{})
	app := New()
	app.Get("/", func(c *Context) error {
		_, _ = io.WriteString(c.Writer, "one\n")
		c.Writer.(http.Flusher).Flush()
		<-release
		return nil
	})
	srv := httptest.NewServer(app)
	defer srv.Close()
	defer close(release)

	resp, err := newResponseTestClient().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	buf := make([]byte, 4)
	if _, err := io.ReadFull(resp.Body, buf); err != nil {
		t.Fatalf("read before release: %v", err)
	}
	if string(buf) != "one\n" {
		t.Fatalf("got %q, want %q", buf, "one\n")
	}
}

func TestHijackMarksStarted(t *testing.T) {
	app := New()
	app.Get("/", func(c *Context) error {
		conn, _, err := http.NewResponseController(c.Writer).Hijack()
		if err != nil {
			return err
		}
		defer conn.Close()
		_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nhi")
		return errors.New("after hijack")
	})
	var serverLog strings.Builder
	srv := httptest.NewUnstartedServer(app)
	srv.Config.ErrorLog = log.New(&serverLog, "", 0)
	srv.Start()

	resp, err := newResponseTestClient().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	srv.Close()

	if string(body) != "hi" {
		t.Fatalf("body = %q, want %q", body, "hi")
	}
	// The error handler must not write to the hijacked connection.
	if got := serverLog.String(); got != "" {
		t.Fatalf("server logged %q, want nothing", got)
	}
}

func TestHijackUnsupported(t *testing.T) {
	var handlerErr error
	app := New()
	app.OnError(func(c *Context, err error) {
		handlerErr = err
		_ = c.Text(http.StatusInternalServerError, "failed")
	})
	app.Get("/", func(c *Context) error {
		_, _, err := http.NewResponseController(c.Writer).Hijack()
		return err
	})

	rec := app.TestPath(http.MethodGet, "/", nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if !errors.Is(handlerErr, http.ErrNotSupported) {
		t.Fatalf("error = %v, want http.ErrNotSupported", handlerErr)
	}
}

func TestBodyLimitClosesConnection(t *testing.T) {
	app := New()
	app.Use(BodyLimit(4))
	app.Post("/", func(c *Context) error {
		var v string
		return c.BindJSON(&v)
	})
	srv := httptest.NewServer(app)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader(`"long enough"`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := newResponseTestClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", resp.StatusCode)
	}
	if !resp.Close {
		t.Fatal("resp.Close = false, want connection closed")
	}
}
