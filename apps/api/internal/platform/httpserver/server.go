package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Run serves HTTP until ctx is canceled or the listener fails.
func Run(ctx context.Context, addr string, logger *slog.Logger) error {
	return run(ctx, addr, logger, newHandler(), 8*time.Second)
}

// RunWithStorefront adds the opt-in commerce API without changing health checks.
func RunWithStorefront(ctx context.Context, addr string, logger *slog.Logger, routes http.Handler) error {
	mux := http.NewServeMux()
	mux.Handle("/v1/", routes)
	mux.Handle("/", newHandler())
	return run(ctx, addr, logger, mux, 8*time.Second)
}

func run(ctx context.Context, addr string, logger *slog.Logger, handler http.Handler, readTimeout time.Duration) error {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       readTimeout,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	logger.Info("api started", "address", listener.Addr().String())

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP: %w", err)
		}
		if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		logger.Info("api stopped")
		return nil
	}
}
