package tests

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	. "github.com/SVGamage/Fuse"
)

func TestServeGracefulContextInvalidAddr(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := &http.Server{
		Addr:    ":bad",
		Handler: http.NewServeMux(),
	}

	if err := ServeGracefulContext(ctx, srv, time.Second); err == nil {
		t.Fatal("ServeGracefulContext() error = nil, want non-nil")
	}
}

func TestServeGracefulContextShutdownOnCancel(t *testing.T) {
	app := New()
	app.Get("/", func(c *Context) error {
		return c.Text(http.StatusOK, "ok")
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := &http.Server{
		Addr:    "127.0.0.1:0",
		Handler: app,
	}

	done := make(chan error, 1)
	go func() {
		done <- ServeGracefulContext(ctx, srv, 2*time.Second)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("ServeGracefulContext() error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ServeGracefulContext() did not shut down in time")
	}
}

func TestDefaultGracefulConfig(t *testing.T) {
	cfg := DefaultGracefulConfig()

	if cfg.ShutdownTimeout <= 0 {
		t.Fatalf("ShutdownTimeout = %v, want > 0", cfg.ShutdownTimeout)
	}

	if cfg.ReadHeaderTimeout <= 0 {
		t.Fatalf("ReadHeaderTimeout = %v, want > 0", cfg.ReadHeaderTimeout)
	}

	if len(cfg.Signals) == 0 {
		t.Fatal("Signals is empty, want defaults")
	}
}

func TestServeGracefulWithConfigInvalidAddr(t *testing.T) {
	cfg := DefaultGracefulConfig()
	cfg.Signals = []os.Signal{os.Interrupt}

	err := ServeGracefulWithConfig(":bad", http.NewServeMux(), cfg)
	if err == nil {
		t.Fatal("ServeGracefulWithConfig() error = nil, want non-nil")
	}
}

func TestServeGracefulWithConfigNilHandler(t *testing.T) {
	err := ServeGracefulWithConfig(":8080", nil, DefaultGracefulConfig())
	if err == nil {
		t.Fatal("ServeGracefulWithConfig() error = nil, want non-nil")
	}
}
