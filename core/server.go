package core

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const defaultShutdownTimeout = 10 * time.Second
const defaultReadHeaderTimeout = 5 * time.Second

var defaultGracefulSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}

var errNilContext = errors.New("fuse: context is nil")
var errNilServer = errors.New("fuse: server is nil")
var errNilHandler = errors.New("fuse: handler is nil")

type GracefulConfig struct {
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
	Signals           []os.Signal
}

func DefaultGracefulConfig() GracefulConfig {
	return GracefulConfig{
		ShutdownTimeout:   defaultShutdownTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		Signals:           append([]os.Signal(nil), defaultGracefulSignals...),
	}
}

func ServeGraceful(addr string, handler http.Handler, shutdownTimeout time.Duration) error {
	cfg := DefaultGracefulConfig()
	cfg.ShutdownTimeout = shutdownTimeout

	return ServeGracefulWithConfig(addr, handler, cfg)
}

func ServeGracefulWithConfig(addr string, handler http.Handler, cfg GracefulConfig) error {
	if handler == nil {
		return errNilHandler
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: effectiveReadHeaderTimeout(cfg.ReadHeaderTimeout),
	}

	ctx, stop := signal.NotifyContext(context.Background(), effectiveSignals(cfg.Signals)...)
	defer stop()

	return ServeGracefulContext(ctx, srv, cfg.ShutdownTimeout)
}

func ServeGracefulContext(ctx context.Context, srv *http.Server, shutdownTimeout time.Duration) error {
	if ctx == nil {
		return errNilContext
	}

	if srv == nil {
		return errNilServer
	}

	errCh := make(chan error, 1)
	go func() {
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}

		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Printf("fuse: shutdown signal received")
	}

	effectiveTimeout := effectiveShutdownTimeout(shutdownTimeout)
	log.Printf("fuse: draining in-flight requests (timeout=%s)", effectiveTimeout)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), effectiveTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("fuse: graceful shutdown failed: %v", err)
		return err
	}

	log.Printf("fuse: graceful shutdown complete")

	return <-errCh
}

func effectiveShutdownTimeout(timeout time.Duration) time.Duration {
	if timeout <= 0 {
		return defaultShutdownTimeout
	}

	return timeout
}

func effectiveReadHeaderTimeout(timeout time.Duration) time.Duration {
	if timeout <= 0 {
		return defaultReadHeaderTimeout
	}

	return timeout
}

func effectiveSignals(signals []os.Signal) []os.Signal {
	if len(signals) == 0 {
		return append([]os.Signal(nil), defaultGracefulSignals...)
	}

	return append([]os.Signal(nil), signals...)
}
