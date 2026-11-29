package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Phase 0 owns process lifecycle only. The outbox relay is added in Phase 1.
	logger.Info("worker started")
	<-ctx.Done()
	logger.Info("worker stopped")
}
