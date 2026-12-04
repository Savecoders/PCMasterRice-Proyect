package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/httpserver"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/storefrontdemo"
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	routes, closeStores, err := storefrontdemo.Open(ctx, addr)
	if err != nil {
		logger.Error("api configuration failed", "error", err)
		return 1
	}
	defer closeStores()
	if routes == nil {
		err = httpserver.Run(ctx, addr, logger)
	} else {
		err = httpserver.RunWithStorefront(ctx, addr, logger, routes)
	}
	if err != nil {
		logger.Error("api failed", "error", err)
		return 1
	}
	return 0
}
