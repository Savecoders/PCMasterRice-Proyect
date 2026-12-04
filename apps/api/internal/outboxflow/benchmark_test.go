package outboxflow_test

import (
	"io"
	"log/slog"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/outbox"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/rabbitmq"
)

func BenchmarkConfirmedOutboxBatch(b *testing.B) {
	f := newFixture(b)
	ch, dsn := openBroker(b)
	queue := testQueue(b, ch)
	if err := ch.QueueBind(queue, "ecommerce.order.*", exchange, false, nil); err != nil {
		b.Fatal(err)
	}
	publisher := rabbitmq.New(dsn, exchange)
	b.Cleanup(func() { _ = publisher.Close() })
	relay := outbox.NewRelay(outbox.NewPostgres(f.pool), publisher, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	const size = 8
	for range size {
		f.record(b)
	}
	if n, err := relay.RunOnce(b.Context()); err != nil || n != size {
		b.Fatalf("warm broker and PostgreSQL: events=%d error=%v", n, err)
	}
	if _, err := ch.QueuePurge(queue, false); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		for range size {
			f.record(b)
		}
		b.StartTimer()

		n, err := relay.RunOnce(b.Context())
		if err != nil || n != size {
			b.Fatalf("relay batch: events=%d error=%v", n, err)
		}

		b.StopTimer()
		if _, err := ch.QueuePurge(queue, false); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
	}
	b.ReportMetric(float64(size), "events/op")
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/(float64(b.N)*size), "ns/event")
}
