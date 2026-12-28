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

// GracefulConfig configures ServeGracefulWithConfig. Zero values use the defaults
// described in DefaultGracefulConfig.
type GracefulConfig struct {
	// ShutdownTimeout is how long to wait for running requests to finish.
	ShutdownTimeout time.Duration
	// ReadHeaderTimeout limits how long a client may take to send its headers.
	ReadHeaderTimeout time.Duration
	// Signals are the signals that start a shutdown.
	Signals []os.Signal
}

// DefaultGracefulConfig returns a 10 second shutdown timeout, a 5 second read
// header timeout, and the interrupt and SIGTERM signals.
func DefaultGracefulConfig() GracefulConfig {
	return GracefulConfig{
		ShutdownTimeout:   defaultShutdownTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		Signals:           append([]os.Signal(nil), defaultGracefulSignals...),
	}
}

// ServeGraceful serves handler on addr until the process receives an interrupt or
// SIGTERM. It then stops accepting connections and waits up to shutdownTimeout
// for running requests to finish. It returns nil after a clean shutdown.
func ServeGraceful(addr string, handler http.Handler, shutdownTimeout time.Duration) error {
	cfg := DefaultGracefulConfig()
	cfg.ShutdownTimeout = shutdownTimeout

	return ServeGracefulWithConfig(addr, handler, cfg)
}

// ServeGracefulWithConfig is like ServeGraceful, with control over the timeouts
// and signals. Start from DefaultGracefulConfig and change what you need.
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

// ServeGracefulContext runs srv until ctx is done, then shuts it down gracefully.
// Use it to configure the http.Server yourself or to control when it stops. A
// shutdownTimeout of zero or less means the default of 10 seconds.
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
