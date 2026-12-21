// Package storefrontdemo wires local commerce routes without enabling payments or the outbox.
package storefrontdemo

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	redisstore "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/infrastructure/redisstore"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/infrastructure/postgres"
	orders "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/application"
	orderstore "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/infrastructure/postgres"
	paymentsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/application"
	paymentspg "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/infrastructure/postgres"
	stripeadapter "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/infrastructure/stripe"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/platform/storefrontauth"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/platform/storefronthttp"
	reviewsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/application"
	reviewspg "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/infrastructure/postgres"
	waitlistapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/application"
	waitlistpg "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/infrastructure/postgres"
	wishlistsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/application"
	wishlistspg "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/infrastructure/postgres"
)

// Open returns nil routes in the default health-only mode. The demo mode
// accepts only explicit loopback endpoints, with a named disposable database.
func Open(ctx context.Context, bind string, logger *slog.Logger) (http.Handler, func(), error) {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	switch os.Getenv("COMMERCE_DEMO") {
	case "", "0":
		return nil, func() {}, nil
	case "1":
	default:
		return nil, nil, errors.New("COMMERCE_DEMO must be 0 or 1")
	}
	host, _, err := net.SplitHostPort(bind)
	if err != nil || !loopback(host) {
		return nil, nil, errors.New("commerce demo requires a literal loopback HTTP_ADDR")
	}
	authMode := os.Getenv("COMMERCE_AUTH_MODE")
	fixtures := authMode == "" && os.Getenv("STOREFRONT_TEST_FIXTURES") == "1"
	verifier, err := storefrontauth.NewCustomer(os.Getenv("COMMERCE_API_SECRET"), authMode == "social", fixtures)
	if err != nil {
		return nil, nil, err
	}

	pgURL, redisURL := os.Getenv("COMMERCE_PG_URL"), os.Getenv("COMMERCE_REDIS_URL")
	if !localURL(pgURL, "postgres", "/storefront_demo", "sslmode=disable") &&
		!localURL(pgURL, "postgres", "/ecommerce_db", "sslmode=disable") {
		return nil, nil, errors.New("COMMERCE_PG_URL must point to the local storefront_demo or ecommerce_db database")
	}
	if !localURL(redisURL, "redis", "/0", "") {
		return nil, nil, errors.New("COMMERCE_REDIS_URL must point to a local authenticated Redis instance")
	}
	pg, err := pgxpool.ParseConfig(pgURL)
	if err != nil {
		return nil, nil, errors.New("invalid local PostgreSQL configuration")
	}
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, nil, errors.New("invalid local Redis configuration")
	}
	pg.MaxConns = 8
	pg.MaxConnLifetime = 30 * time.Minute
	pg.MaxConnIdleTime = 5 * time.Minute
	pg.HealthCheckPeriod = time.Minute
	options.PoolSize = 8
	options.DialTimeout = 2 * time.Second
	options.ReadTimeout = 2 * time.Second
	options.WriteTimeout = 2 * time.Second
	options.ContextTimeoutEnabled = true
	options.MaxRetries = -1 // Cart WATCH conflicts are retried at the adapter boundary.
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(startup, pg)
	if err != nil {
		return nil, nil, errors.New("could not initialize local PostgreSQL")
	}
	cache := redis.NewClient(options)
	closeStores := func() {
		if err := cache.Close(); err != nil {
			logger.Warn("redis close failed", slog.Any("error", err))
		}
		pool.Close()
	}
	if pool.Ping(startup) != nil || cache.Ping(startup).Err() != nil {
		closeStores()
		return nil, nil, errors.New("local commerce stores are unavailable")
	}

	carts := redisstore.New(cache)
	checkout := orders.NewCheckout(orderstore.NewCheckoutStore(pool), carts, orders.WithCheckoutLogger(logger))
	waitlists := waitlistapp.NewService(waitlistpg.New(pool))
	wishlists := wishlistsapp.NewService(wishlistspg.New(pool))
	reviews := reviewsapp.NewService(reviewspg.New(pool))
	opts := []storefronthttp.Option{
		storefronthttp.WithLogger(logger),
		storefronthttp.WithWaitlist(waitlists),
		storefronthttp.WithWishlists(wishlists),
		storefronthttp.WithReviews(reviews),
	}
	if whSecret := os.Getenv("STRIPE_WEBHOOK_SECRET"); len(whSecret) >= 24 {
		base := os.Getenv("BETTER_AUTH_URL")
		if base == "" {
			base = "http://127.0.0.1:3000"
		}
		var gw paymentsapp.Gateway
		if stripeKey := os.Getenv("STRIPE_SECRET_KEY"); stripeKey != "" {
			gw = stripeadapter.NewHTTPAdapter(stripeKey)
		} else {
			gw = stripeadapter.NewSandboxAdapter(base)
		}
		opts = append(opts, storefronthttp.WithPayments(
			paymentsapp.NewService(
				paymentspg.New(pool),
				gw,
				whSecret,
				paymentsapp.WithAllowedOrigin(base),
			),
		))
	}
	return storefronthttp.New(
		catalog.New(pool),
		carts,
		checkout,
		verifier.Verify,
		opts...,
	), closeStores, nil
}

func localURL(raw, scheme, path, query string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != scheme || !loopback(u.Hostname()) ||
		u.Path != path || u.RawQuery != query || u.Fragment != "" || u.User == nil {
		return false
	}
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	password, present := u.User.Password()
	return err == nil && port > 0 && present && len(password) >= 24 &&
		(scheme == "redis" || u.User.Username() != "")
}

func loopback(host string) bool {
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}
