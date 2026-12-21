// Package rabbitmq runs bounded RabbitMQ consumer worker pools with manual ACK,
// bounded transient retry backoff, broker-disconnect detection, and DLQ routing.
package rabbitmq

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	syncapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/application"
	syncdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

const (
	defaultMaxRetries = 5
	defaultRetryDelay = 50 * time.Millisecond
	maxRetryDelay     = 2 * time.Second
	maxTrackedKeys    = 4096
)

type deliveryOutcome int

const (
	outcomeAck deliveryOutcome = iota
	outcomeRetry
	outcomeDLQ
)

type messageHandler interface {
	Handle(ctx context.Context, raw []byte) (bool, error)
}

type queuedDelivery struct {
	queue string
	d     amqp.Delivery
}

type Consumer struct {
	url        string
	queues     []string
	prefetch   int
	workers    int
	maxRetries int
	retryDelay time.Duration
	projector  messageHandler
	logger     *slog.Logger

	retryMu  sync.Mutex
	attempts map[string]int
}

func NewConsumer(
	url string,
	queues []string,
	prefetch int,
	workers int,
	projector *syncapp.Projector,
	logger *slog.Logger,
) *Consumer {
	return newConsumerWithHandler(url, queues, prefetch, workers, defaultMaxRetries, defaultRetryDelay, projector, logger)
}

func newConsumerWithHandler(
	url string,
	queues []string,
	prefetch int,
	workers int,
	maxRetries int,
	retryDelay time.Duration,
	projector messageHandler,
	logger *slog.Logger,
) *Consumer {
	if prefetch < 1 {
		prefetch = 10
	}
	if workers < 1 {
		workers = 2
	}
	if maxRetries < 1 {
		maxRetries = defaultMaxRetries
	}
	if retryDelay <= 0 {
		retryDelay = defaultRetryDelay
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Consumer{
		url:        url,
		queues:     queues,
		prefetch:   prefetch,
		workers:    workers,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
		projector:  projector,
		logger:     logger,
		attempts:   make(map[string]int),
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	conn, err := amqp.Dial(c.url)
	if err != nil {
		return fmt.Errorf("rabbitmq consumer dial: %w", err)
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("rabbitmq consumer channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err := ch.Qos(c.prefetch, 0, false); err != nil {
		return fmt.Errorf("rabbitmq consumer qos: %w", err)
	}

	connClose := conn.NotifyClose(make(chan *amqp.Error, 1))
	chClose := ch.NotifyClose(make(chan *amqp.Error, 1))
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	jobs := make(chan queuedDelivery, c.prefetch*max(len(c.queues), 1))
	var wg sync.WaitGroup
	for range c.workers {
		wg.Go(func() {
			for {
				select {
				case <-runCtx.Done():
					return
				case item, ok := <-jobs:
					if !ok {
						return
					}
					c.process(runCtx, item.queue, item.d)
				}
			}
		})
	}

	var pumpWG sync.WaitGroup
	for _, queue := range c.queues {
		deliveries, err := ch.Consume(queue, "", false, false, false, false, nil)
		if err != nil {
			cancelRun()
			_ = ch.Close()
			pumpWG.Wait()
			close(jobs)
			wg.Wait()
			return fmt.Errorf("rabbitmq consume %s: %w", queue, err)
		}
		qName := queue
		pumpWG.Go(func() {
			for {
				select {
				case <-runCtx.Done():
					return
				case d, ok := <-deliveries:
					if !ok {
						return
					}
					select {
					case jobs <- queuedDelivery{queue: qName, d: d}:
					case <-runCtx.Done():
						return
					}
				}
			}
		})
	}

	pumpsDone := make(chan struct{})
	go func() {
		pumpWG.Wait()
		close(pumpsDone)
	}()

	var runErr error
	select {
	case <-ctx.Done():
	case amqpErr := <-connClose:
		if ctx.Err() == nil {
			if amqpErr != nil {
				runErr = fmt.Errorf("rabbitmq connection closed: %w", amqpErr)
			} else {
				runErr = errors.New("rabbitmq connection closed")
			}
		}
	case amqpErr := <-chClose:
		if ctx.Err() == nil {
			if amqpErr != nil {
				runErr = fmt.Errorf("rabbitmq channel closed: %w", amqpErr)
			} else {
				runErr = errors.New("rabbitmq channel closed")
			}
		}
	case <-pumpsDone:
		if ctx.Err() == nil {
			runErr = errors.New("rabbitmq delivery channels closed unexpectedly")
		}
	}

	cancelRun()
	_ = ch.Close()
	<-pumpsDone
	close(jobs)
	wg.Wait()
	return runErr
}

func messageKey(queue, messageID string, body []byte) string {
	if messageID != "" {
		return queue + ":" + messageID
	}
	sum := sha256.Sum256(body)
	return queue + ":" + hex.EncodeToString(sum[:16])
}

func (c *Consumer) recordAttempt(key string) int {
	c.retryMu.Lock()
	defer c.retryMu.Unlock()
	if len(c.attempts) >= maxTrackedKeys {
		clear(c.attempts)
	}
	c.attempts[key]++
	return c.attempts[key]
}

func (c *Consumer) clearAttempt(key string) {
	c.retryMu.Lock()
	delete(c.attempts, key)
	c.retryMu.Unlock()
}

func (c *Consumer) decide(ctx context.Context, queue, routingKey, messageID string, body []byte) (deliveryOutcome, time.Duration) {
	key := messageKey(queue, messageID, body)
	_, err := c.projector.Handle(ctx, body)
	if err == nil {
		c.clearAttempt(key)
		return outcomeAck, 0
	}
	if errors.Is(err, syncdomain.ErrInvalidEnvelope) {
		c.clearAttempt(key)
		c.logger.WarnContext(ctx, "rejecting invalid RabbitMQ message to DLQ",
			slog.String("queue", queue),
			slog.String("routing_key", routingKey),
			slog.String("message_id", messageID),
		)
		return outcomeDLQ, 0
	}

	attempt := c.recordAttempt(key)
	if attempt >= c.maxRetries {
		c.clearAttempt(key)
		c.logger.ErrorContext(ctx, "exhausted RabbitMQ retries; routing message to DLQ",
			slog.String("queue", queue),
			slog.String("routing_key", routingKey),
			slog.String("message_id", messageID),
			slog.Int("attempts", attempt),
			slog.Any("error", err),
		)
		return outcomeDLQ, 0
	}

	backoff := min(c.retryDelay*time.Duration(1<<(attempt-1)), maxRetryDelay)
	c.logger.WarnContext(ctx, "retrying transient RabbitMQ projection error",
		slog.String("queue", queue),
		slog.String("routing_key", routingKey),
		slog.String("message_id", messageID),
		slog.Int("attempt", attempt),
		slog.Int("max_retries", c.maxRetries),
		slog.Any("error", err),
	)
	return outcomeRetry, backoff
}

func (c *Consumer) process(ctx context.Context, queue string, d amqp.Delivery) {
	outcome, wait := c.decide(ctx, queue, d.RoutingKey, d.MessageId, d.Body)
	switch outcome {
	case outcomeAck:
		_ = d.Ack(false)
	case outcomeDLQ:
		_ = d.Nack(false, false)
	case outcomeRetry:
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-timer.C:
			_ = d.Nack(false, true)
		case <-ctx.Done():
		}
	}
}
