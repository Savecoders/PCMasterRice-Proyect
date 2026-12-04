package outboxflow_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/url"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/outbox"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/rabbitmq"
)

func TestRelayAndInbox(t *testing.T) {
	f := newFixture(t)
	ch, dsn := openBroker(t)
	queue := testQueue(t, ch) // Unbound until the unroutable case is checked.
	payment := f.record(t)
	s := outbox.NewPostgres(f.pool)
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))

	// Reserve a loopback port without an AMQP server. The publisher reaches a
	// real socket but cannot open a broker session until the endpoint recovers.
	offline, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = offline.Close() })
	unavailable, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	unavailable.Host = offline.Addr().String()
	failed := rabbitmq.New(unavailable.String(), exchange)
	t.Cleanup(func() { _ = failed.Close() })
	checkBatch(t, outbox.NewRelay(s, failed, log))
	f.assertPublished(t, payment.EventID, false, 1)

	publisher := rabbitmq.New(dsn, exchange)
	t.Cleanup(func() { _ = publisher.Close() })
	relay := outbox.NewRelay(s, publisher, log)
	f.due(t, payment.EventID)
	checkBatch(t, relay) // The healthy broker returns the unroutable publish.
	f.assertPublished(t, payment.EventID, false, 2)
	if err := ch.QueueBind(queue, "ecommerce.order.*", exchange, false, nil); err != nil {
		t.Fatal(err)
	}

	// The process could die after the confirm but before MarkPublished.
	f.due(t, payment.EventID)
	claims, err := s.Claim(t.Context(), 1, time.Minute)
	if err != nil || len(claims) != 1 {
		t.Fatalf("claim before simulated exit: %+v, %v", claims, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	claim := claims[0]
	if err := publisher.Publish(ctx, claim.ID, claim.RoutingKey, claim.Body); err != nil {
		t.Fatal(err)
	}
	f.assertPublished(t, payment.EventID, false, 3)
	f.due(t, payment.EventID)
	checkBatch(t, relay)
	f.assertPublished(t, payment.EventID, true, 4)

	f.initInbox(t)
	for i := range 2 {
		msg, ok, err := ch.Get(queue, false)
		if err != nil || !ok {
			t.Fatalf("delivery %d: found=%t error=%v", i+1, ok, err)
		}
		if msg.MessageId != payment.EventID || msg.RoutingKey != application.PaidEventType || msg.ContentType != "application/json" || msg.DeliveryMode != amqp.Persistent || testContract(msg.Body) != nil || string(msg.Body) != string(claim.Body) {
			t.Fatalf("delivery %d did not preserve the event", i+1)
		}
		if err := f.consume(t.Context(), msg); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok, err := ch.Get(queue, false); err != nil || ok {
		t.Fatalf("expected exactly two successful routes, extra=%t error=%v", ok, err)
	}
	var effects int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM effects WHERE event_id=$1", payment.EventID).Scan(&effects); err != nil || effects != 1 {
		t.Fatalf("effect count=%d error=%v", effects, err)
	}
}

func checkBatch(t testing.TB, r *outbox.Relay) {
	t.Helper()
	if n, err := r.RunOnce(t.Context()); err != nil || n != 1 {
		t.Fatalf("one-event batch = %d, %v", n, err)
	}
}

func (f fixture) assertPublished(t testing.TB, id string, want bool, attempts int) {
	t.Helper()
	var got bool
	var count int
	if err := f.pool.QueryRow(t.Context(), "SELECT published_at IS NOT NULL, attempts FROM outbox_events WHERE event_id=$1", id).Scan(&got, &count); err != nil || got != want || count != attempts {
		t.Fatalf("publish state=%t attempts=%d, want %t/%d, error=%v", got, count, want, attempts, err)
	}
}

func (f fixture) initInbox(t testing.TB) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), `CREATE TABLE inbox_processed_events(event_id uuid PRIMARY KEY); CREATE TABLE effects(event_id uuid NOT NULL);`); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) consume(ctx context.Context, msg amqp.Delivery) error {
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := tx.Exec(ctx, "INSERT INTO inbox_processed_events VALUES ($1) ON CONFLICT DO NOTHING", msg.MessageId)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 1 {
		if _, err := tx.Exec(ctx, "INSERT INTO effects VALUES ($1)", msg.MessageId); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return msg.Ack(false)
}
