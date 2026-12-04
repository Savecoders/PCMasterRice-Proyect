package rabbitmq

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type testChannel struct {
	send func(string, string, bool, bool, amqp.Publishing) error
	seq  uint64
}

func (c *testChannel) PublishWithContext(_ context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	c.seq++
	return c.send(exchange, key, mandatory, immediate, msg)
}
func (c *testChannel) GetNextPublishSeqNo() uint64 { return c.seq + 1 }

func testPublisher(t *testing.T) (*Publisher, *testChannel, *session) {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
	ch := &testChannel{}
	s := &session{socket: a, channel: ch, confirms: make(chan amqp.Confirmation, 1), returns: make(chan amqp.Return, 1), closed: make(chan *amqp.Error, 1), connectionClosed: make(chan *amqp.Error, 1)}
	p := New("amqp://unused", "events")
	p.session = s
	t.Cleanup(func() { _ = p.Close() })
	return p, ch, s
}

func TestPublishDelivery(t *testing.T) {
	p, ch, s := testPublisher(t)
	ch.send = func(exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
		if exchange != "events" || key != "order.paid" || !mandatory || immediate || msg.DeliveryMode != amqp.Persistent || msg.ContentType != "application/json" || msg.MessageId != "event-1" || string(msg.Body) != "{}" {
			t.Errorf("unexpected publish: exchange=%q key=%q mandatory=%v immediate=%v msg=%+v", exchange, key, mandatory, immediate, msg)
		}
		s.confirms <- amqp.Confirmation{DeliveryTag: ch.seq, Ack: true}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for i := 0; i < 2; i++ {
		if err := p.Publish(ctx, "event-1", "order.paid", []byte("{}")); err != nil {
			t.Fatal(err)
		}
		if p.session != s {
			t.Fatal("warm session replaced")
		}
	}
}

func TestPublishNotifications(t *testing.T) {
	for _, tc := range []struct {
		name   string
		notify func(*session)
		want   error
	}{
		{"return and ack ready", func(s *session) {
			s.returns <- amqp.Return{MessageId: "event-1"}
			s.confirms <- amqp.Confirmation{DeliveryTag: 1, Ack: true}
		}, ErrUnroutable},
		{"return only", func(s *session) { s.returns <- amqp.Return{MessageId: "event-1"} }, ErrUnroutable},
		{"foreign return", func(s *session) {
			s.returns <- amqp.Return{MessageId: "old"}
			s.confirms <- amqp.Confirmation{DeliveryTag: 1, Ack: true}
		}, nil},
		{"nack", func(s *session) { s.confirms <- amqp.Confirmation{DeliveryTag: 1} }, nil},
		{"foreign ack", func(s *session) { s.confirms <- amqp.Confirmation{DeliveryTag: 2, Ack: true} }, nil},
		{"channel closed", func(s *session) { close(s.closed); s.confirms <- amqp.Confirmation{DeliveryTag: 1, Ack: true} }, nil},
		{"connection closed", func(s *session) {
			close(s.connectionClosed)
			s.confirms <- amqp.Confirmation{DeliveryTag: 1, Ack: true}
		}, nil},
		{"confirm stream closed", func(s *session) { close(s.confirms) }, nil},
		{"return stream closed", func(s *session) { close(s.returns); s.confirms <- amqp.Confirmation{DeliveryTag: 1, Ack: true} }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, ch, s := testPublisher(t)
			ch.send = func(string, string, bool, bool, amqp.Publishing) error { tc.notify(s); return nil }
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			err := p.Publish(ctx, "event-1", "order.paid", []byte("{}"))
			if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) {
				t.Fatalf("got %v; want failure %v", err, tc.want)
			}
			if p.session != nil {
				t.Fatal("uncertain session retained")
			}
		})
	}
}

func TestReturnWinsReadyConfirm(t *testing.T) {
	// Exercise both select choices repeatedly with both notifications queued.
	// No sleeps or broker scheduling are needed to reproduce this ordering.
	for i := 0; i < 128; i++ {
		s := &session{returns: make(chan amqp.Return, 1), confirms: make(chan amqp.Confirmation, 1)}
		s.returns <- amqp.Return{MessageId: "id"}
		s.confirms <- amqp.Confirmation{DeliveryTag: 1, Ack: true}
		if err := s.wait(context.Background(), "id", 1); !errors.Is(err, ErrUnroutable) {
			t.Fatalf("iteration %d: got %v", i, err)
		}
	}
}

func TestPublishTimeoutAndWriteFailure(t *testing.T) {
	for _, writeFail := range []bool{false, true} {
		t.Run(map[bool]string{false: "timeout", true: "write failure"}[writeFail], func(t *testing.T) {
			p, ch, _ := testPublisher(t)
			ch.send = func(string, string, bool, bool, amqp.Publishing) error {
				if writeFail {
					return errors.New("private transport detail")
				}
				return nil
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()
			err := p.Publish(ctx, "event-1", "order.paid", nil)
			if err == nil {
				t.Fatal("expected failure")
			}
			if !writeFail && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("got %v", err)
			}
			if p.session != nil {
				t.Fatal("session retained")
			}
		})
	}
}

func TestCancellationInterruptsWrite(t *testing.T) {
	p, ch, s := testPublisher(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ch.send = func(string, string, bool, bool, amqp.Publishing) error {
		// Cancel while a real synchronous socket write is blocked. Publish's
		// cancellation hook must close the socket, not just stop awaiting confirms.
		cancel()
		_, err := s.socket.Write([]byte("blocked"))
		return err
	}
	if err := p.Publish(ctx, "id", "key", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if p.session != nil {
		t.Fatal("session retained")
	}
}

func TestInvalidURLRedactsErrors(t *testing.T) {
	p := New("://user:secret@invalid", "events")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := p.Publish(ctx, "id", "key", nil); err != errUncertain {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.session != nil {
		t.Fatal("failed dial retained")
	}
}

func TestCloseClearsSession(t *testing.T) {
	p, _, _ := testPublisher(t)
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if p.session != nil {
		t.Fatal("closed session retained")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDeadlineAndClose(t *testing.T) {
	p := New("amqp://user:secret@invalid", "events")
	if err := p.Publish(context.Background(), "id", "key", nil); err == nil {
		t.Fatal("missing deadline accepted")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}
