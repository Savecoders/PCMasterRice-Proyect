package rabbitmq

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"net"
	"sync"
	"sync/atomic"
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
	for range 2 {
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
	for i := range 128 {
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
	if err := p.Publish(ctx, "id", "key", nil); !errors.Is(err, errUncertain) || err.Error() != errUncertain.Error() {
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

func TestWarmSessionSurvivesInitialPublishDeadline(t *testing.T) {
	t.Parallel()
	addr, accepts := startFakeAMQPBroker(t)
	p := New("amqp://guest:guest@"+addr+"/", "events")
	t.Cleanup(func() { _ = p.Close() })

	firstCtx, firstCancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer firstCancel()
	if err := p.Publish(firstCtx, "event-1", "order.paid", []byte(`{}`)); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}
	firstSession := p.session

	// Wait past the first publish deadline. The warm connection's reader must
	// not inherit the handshake read deadline and tear down the socket.
	time.Sleep(90 * time.Millisecond)

	secondCtx, secondCancel := context.WithTimeout(t.Context(), time.Second)
	defer secondCancel()
	if err := p.Publish(secondCtx, "event-2", "order.paid", []byte(`{}`)); err != nil {
		t.Fatalf("second publish on warm session failed: %v", err)
	}
	if p.session != firstSession {
		t.Fatal("warm session was dropped after initial publish deadline")
	}
	if got := accepts.Load(); got != 1 {
		t.Fatalf("broker accepted %d connections, want 1", got)
	}
}

func startFakeAMQPBroker(t *testing.T) (string, *atomic.Int32) {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var accepts atomic.Int32
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			accepts.Add(1)
			wg.Go(func() {
				defer func() { _ = conn.Close() }()
				serveFakeAMQPConn(conn)
			})
		}
	})
	t.Cleanup(func() {
		_ = ln.Close()
		wg.Wait()
	})
	return ln.Addr().String(), &accepts
}

func serveFakeAMQPConn(c net.Conn) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(c, header); err != nil {
		return
	}
	// Connection.Start (10, 10)
	startArgs := []byte{
		0, 9, // major, minor
		0, 0, 0, 0, // empty server-properties table
		0, 0, 0, 5, 'P', 'L', 'A', 'I', 'N', // mechanisms
		0, 0, 0, 5, 'e', 'n', '_', 'U', 'S', // locales
	}
	if err := writeAMQPMethod(c, 0, 10, 10, startArgs); err != nil {
		return
	}
	// Connection.StartOk (10, 11)
	if _, _, _, err := readAMQPFrame(c); err != nil {
		return
	}
	// Connection.Tune (10, 30): channel-max=2047, frame-max=131072, heartbeat=0
	tuneArgs := make([]byte, 8)
	binary.BigEndian.PutUint16(tuneArgs[0:2], 2047)
	binary.BigEndian.PutUint32(tuneArgs[2:6], 131072)
	binary.BigEndian.PutUint16(tuneArgs[6:8], 0)
	if err := writeAMQPMethod(c, 0, 10, 30, tuneArgs); err != nil {
		return
	}
	var seq uint64
	for {
		frameType, ch, payload, err := readAMQPFrame(c)
		if err != nil {
			return
		}
		if frameType != 1 || len(payload) < 4 {
			continue
		}
		classID := binary.BigEndian.Uint16(payload[0:2])
		methodID := binary.BigEndian.Uint16(payload[2:4])
		switch {
		case classID == 10 && methodID == 31: // Connection.TuneOk
		case classID == 10 && methodID == 40: // Connection.Open
			if err := writeAMQPMethod(c, 0, 10, 41, []byte{0}); err != nil {
				return
			}
		case classID == 20 && methodID == 10: // Channel.Open
			if err := writeAMQPMethod(c, ch, 20, 11, []byte{0, 0, 0, 0}); err != nil {
				return
			}
		case classID == 85 && methodID == 10: // Confirm.Select
			if err := writeAMQPMethod(c, ch, 85, 11, nil); err != nil {
				return
			}
		case classID == 60 && methodID == 40: // Basic.Publish
			// Read header frame (type 2) to get body size.
			ft, _, hdr, err := readAMQPFrame(c)
			if err != nil || ft != 2 || len(hdr) < 12 {
				return
			}
			remaining := binary.BigEndian.Uint64(hdr[4:12])
			for remaining > 0 {
				bft, _, body, err := readAMQPFrame(c)
				if err != nil || bft != 3 {
					return
				}
				if uint64(len(body)) >= remaining {
					remaining = 0
				} else {
					remaining -= uint64(len(body))
				}
			}
			seq++
			ackArgs := make([]byte, 9)
			binary.BigEndian.PutUint64(ackArgs[0:8], seq)
			if err := writeAMQPMethod(c, ch, 60, 80, ackArgs); err != nil {
				return
			}
		}
	}
}

func readAMQPFrame(r io.Reader) (byte, uint16, []byte, error) {
	var hdr [7]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, 0, nil, err
	}
	size := binary.BigEndian.Uint32(hdr[3:7])
	buf := make([]byte, size+1)
	if _, err := io.ReadFull(r, buf); err != nil {
		return 0, 0, nil, err
	}
	return hdr[0], binary.BigEndian.Uint16(hdr[1:3]), buf[:size], nil
}

func writeAMQPMethod(w io.Writer, ch, classID, methodID uint16, args []byte) error {
	payloadLen := 4 + len(args)
	if payloadLen < 0 || payloadLen > math.MaxUint32 {
		return errors.New("amqp frame too large")
	}
	frame := make([]byte, 7+payloadLen+1)
	frame[0] = 1
	binary.BigEndian.PutUint16(frame[1:3], ch)
	binary.BigEndian.PutUint32(frame[3:7], uint32(payloadLen))
	binary.BigEndian.PutUint16(frame[7:9], classID)
	binary.BigEndian.PutUint16(frame[9:11], methodID)
	copy(frame[11:11+len(args)], args)
	frame[len(frame)-1] = 0xCE
	_, err := w.Write(frame)
	return err
}
