package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	paymentsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/application"
	stripeadapter "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/infrastructure/stripe"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/platform/outbox"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/platform/rabbitmq"
	syncapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/application"
	syncpg "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/infrastructure/postgres"
	syncrmq "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/infrastructure/rabbitmq"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(logger); err != nil {
		logger.Error("worker failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if os.Getenv("ECOMMERCE_WORKER_ENABLED") != "1" {
		logger.Info("worker started")
		<-ctx.Done()
		logger.Info("worker stopped")
		return nil
	}

	pgURL := os.Getenv("COMMERCE_PG_URL")
	rabbitURL := os.Getenv("COMMERCE_RABBITMQ_URL")
	if pgURL == "" || rabbitURL == "" {
		return os.ErrInvalid
	}

	pool, err := pgxpool.New(ctx, pgURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	var refunder paymentsapp.Gateway
	if key := os.Getenv("STRIPE_SECRET_KEY"); key != "" {
		refunder = stripeadapter.NewHTTPAdapter(key)
	} else {
		refunder = stripeadapter.NewSandboxAdapter("http://127.0.0.1:3000")
	}

	publisher := rabbitmq.New(rabbitURL, "tecnosmart.ecommerce.events")
	defer func() { _ = publisher.Close() }()
	relay := outbox.NewRelay(outbox.NewPostgres(pool), publisher, logger)
	projector := syncapp.NewProjector(syncpg.New(pool), refunder)
	consumer := syncrmq.NewConsumer(
		rabbitURL,
		[]string{
			"ecommerce.catalog.sync",
			"ecommerce.stock.sync",
			"ecommerce.order.saga",
		},
		10,
		4,
		projector,
		logger,
	)

	logger.Info("ecommerce worker started", slog.String("mode", "phase4-live"))

	var wg sync.WaitGroup
	wg.Go(func() {
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			_, _ = relay.RunOnce(ctx)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	})

	wg.Go(func() {
		if err := consumer.Run(ctx); err != nil && ctx.Err() == nil {
			logger.Error("rabbitmq consumer exited", slog.Any("error", err))
			stop()
		}
	})

	<-ctx.Done()
	wg.Wait()
	logger.Info("ecommerce worker stopped")
	return nil
}
