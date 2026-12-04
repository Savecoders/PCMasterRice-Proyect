package outboxflow_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/application"
	orders "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/infrastructure/postgres"
)

const exchange = "tecnosmart.ecommerce.events"

// These tests use a synthetic payload, not the canonical platform-infra contract.
var payload = json.RawMessage(`{"test_fixture":true}`)

func testContract(body []byte) error {
	var event struct {
		ID       string          `json:"event_id"`
		Type     string          `json:"event_type"`
		Version  int             `json:"version"`
		Occurred time.Time       `json:"occurred_at"`
		Trace    string          `json:"correlation_id"`
		Producer string          `json:"producer"`
		Payload  json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return err
	}
	if event.ID == "" || event.Type != application.PaidEventType || event.Version != 1 ||
		event.Occurred.IsZero() || event.Trace == "" || event.Producer != "ecommerce-api" || string(event.Payload) != string(payload) {
		return errors.New("not an outbox integration fixture")
	}
	return nil
}

type fixture struct {
	pool     *pgxpool.Pool
	recorder *application.Recorder
}

func newFixture(t testing.TB) fixture {
	t.Helper()
	if testing.Short() {
		t.Skip("requires disposable PostgreSQL and RabbitMQ")
	}
	dsn := localTestURL(t, "OUTBOX_TEST_PG_URL", "/outbox_test")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid disposable PostgreSQL URL")
	}
	schema := pgx.Identifier{"outbox_" + hex.EncodeToString(randBytes(8))}.Sanitize()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.MaxConns = 4
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("could not initialize disposable PostgreSQL pool")
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	migration, err := os.ReadFile("../../migrations/0001_orders_outbox.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	return fixture{pool: pool, recorder: application.NewRecorder(orders.New(pool), testContract)}
}

func localTestURL(t testing.TB, name, path string) string {
	t.Helper()
	value := os.Getenv(name)
	if value == "" {
		t.Skipf("set %s for disposable-services tests", name)
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() != "127.0.0.1" || parsed.Port() == "" || parsed.Path != path {
		t.Fatalf("%s must name the disposable loopback service at %s", name, path)
	}
	return value
}

func openBroker(t testing.TB) (*amqp.Channel, string) {
	t.Helper()
	dsn := localTestURL(t, "OUTBOX_TEST_AMQP_URL", "/outbox_test")
	conn, err := amqp.DialConfig(dsn, amqp.Config{Dial: amqp.DefaultDial(5 * time.Second)})
	if err != nil {
		t.Fatal("could not connect to disposable RabbitMQ")
	}
	t.Cleanup(func() { _ = conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	// The test broker and vhost are isolated from any platform-infra topology.
	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	return ch, dsn
}

func testQueue(t testing.TB, ch *amqp.Channel) string {
	t.Helper()
	q, err := ch.QueueDeclare("outbox.test."+hex.EncodeToString(randBytes(8)), true, false, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = ch.QueueDelete(q.Name, false, false, false) })
	return q.Name
}

func randBytes(n int) []byte {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return buf
}

func testID() string {
	id := randBytes(16)
	id[6] = 0x40 | (id[6] & 0x0f)
	id[8] = 0x80 | (id[8] & 0x3f)
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}

func (f fixture) payment(t testing.TB) application.Payment {
	t.Helper()
	p := application.Payment{OrderID: testID(), EventID: testID(), CorrelationID: testID(), OccurredAt: time.Now(), Payload: payload}
	if _, err := f.pool.Exec(t.Context(), "INSERT INTO web_orders VALUES ($1, 'PAYMENT_PROCESSING')", p.OrderID); err != nil {
		t.Fatal(err)
	}
	return p
}

func (f fixture) record(t testing.TB) application.Payment {
	t.Helper()
	p := f.payment(t)
	if changed, err := f.recorder.RecordPaid(t.Context(), p); err != nil || !changed {
		t.Fatalf("record fixture: changed=%t error=%v", changed, err)
	}
	return p
}

func (f fixture) due(t testing.TB, id string) {
	t.Helper()
	// Advance a test row's schedule rather than waiting for retry/lease time.
	if _, err := f.pool.Exec(t.Context(), "UPDATE outbox_events SET next_attempt_at=statement_timestamp() WHERE event_id=$1", id); err != nil {
		t.Fatal(err)
	}
}
