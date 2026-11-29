// Package rabbitmq publishes outbox messages without declaring broker topology.
package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ErrUnroutable means the broker returned the in-flight message.
var ErrUnroutable = errors.New("rabbitmq: message unroutable")
var errUncertain = errors.New("rabbitmq: publication not confirmed")

type publishChannel interface {
	PublishWithContext(context.Context, string, string, bool, bool, amqp.Publishing) error
	GetNextPublishSeqNo() uint64
}

type session struct {
	socket           net.Conn
	channel          publishChannel
	confirms         chan amqp.Confirmation
	returns          chan amqp.Return
	closed           chan *amqp.Error
	connectionClosed chan *amqp.Error
}

// Publisher reuses one connection and confirm channel. Publish and Close must
// not be called concurrently; a single relay goroutine owns each instance.
// Every Publish requires a finite context deadline. Any failed attempt discards
// its session so stale notifications cannot certify a retry.
type Publisher struct {
	url, exchange string
	session       *session
}

// New constructs a lazy publisher. It does not declare or recover topology.
func New(url, exchange string) *Publisher {
	return &Publisher{url: url, exchange: exchange}
}

// interrupt closes the transport on cancellation, including while the driver's
// synchronous handshake/write ignores ctx. Joining a started callback prevents
// it from closing a warm connection after this operation has returned.
func interrupt(ctx context.Context, socket net.Conn) func() {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		_ = socket.Close()
	})
	return func() {
		if !stop() {
			<-done
		}
	}
}

func (p *Publisher) open(ctx context.Context, deadline time.Time) (func(), error) {
	var socket net.Conn
	stop := func() {}
	conn, err := amqp.DialConfig(p.url, amqp.Config{Dial: func(network, addr string) (net.Conn, error) {
		c, e := (&net.Dialer{}).DialContext(ctx, network, addr)
		if e != nil {
			return nil, e
		}
		socket = c
		stop = interrupt(ctx, c)
		if e = c.SetDeadline(deadline); e != nil {
			_ = c.Close()
			return nil, e
		}
		return c, nil
	}})
	if err != nil {
		stop()
		if socket != nil {
			_ = socket.Close()
		}
		return nil, errUncertain // Never expose URI, credentials, or driver errors.
	}
	s := &session{socket: socket, connectionClosed: conn.NotifyClose(make(chan *amqp.Error, 1))}
	p.session = s
	ch, err := conn.Channel()
	if err == nil {
		s.channel = ch
		// One in-flight publication: one return and one confirmation fit without
		// blocking the driver's ordered dispatch. Do not use NotifyConfirm, whose
		// forwarding goroutine would weaken return-before-confirm ordering.
		s.returns = ch.NotifyReturn(make(chan amqp.Return, 1))
		s.confirms = ch.NotifyPublish(make(chan amqp.Confirmation, 1))
		s.closed = ch.NotifyClose(make(chan *amqp.Error, 1))
		err = ch.Confirm(false)
	}
	if err != nil {
		stop()
		_ = p.Close()
		return nil, errUncertain
	}
	return stop, nil
}

// Publish succeeds only on the matching positive confirm without a return.
// Errors leave delivery ambiguous; the caller must retry with the same eventID.
func (p *Publisher) Publish(ctx context.Context, eventID, routingKey string, body []byte) (err error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return errors.New("rabbitmq: finite context deadline required")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if eventID == "" {
		return errors.New("rabbitmq: event ID required")
	}
	var stop func()
	if p.session == nil {
		stop, err = p.open(ctx, deadline)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
	} else {
		stop = interrupt(ctx, p.session.socket)
	}
	defer func() {
		stop()
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if err != nil {
			_ = p.Close()
		}
	}()
	s := p.session
	if err = s.socket.SetWriteDeadline(deadline); err != nil {
		return errUncertain
	}
	seq := s.channel.GetNextPublishSeqNo()
	if err = s.channel.PublishWithContext(ctx, p.exchange, routingKey, true, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json", MessageId: eventID, Body: body,
	}); err != nil {
		return errUncertain
	}
	if err = s.wait(ctx, eventID, seq); err != nil {
		return err
	}
	if err = s.socket.SetWriteDeadline(time.Time{}); err != nil {
		return errUncertain
	}
	return nil
}

func (s *session) returned(ret amqp.Return, ok bool, eventID string) error {
	if !ok || ret.MessageId != eventID {
		return errUncertain
	}
	return ErrUnroutable
}

func brokerClosed(cause *amqp.Error) error {
	if cause == nil {
		return errUncertain
	}
	// A numeric protocol code aids diagnosis without exposing broker text.
	return fmt.Errorf("%w: broker close code %d", errUncertain, cause.Code)
}

func (s *session) wait(ctx context.Context, eventID string, seq uint64) error {
	select {
	case ret, ok := <-s.returns:
		return s.returned(ret, ok, eventID)
	case cause := <-s.closed:
		return brokerClosed(cause)
	case cause := <-s.connectionClosed:
		return brokerClosed(cause)
	case <-ctx.Done():
		return ctx.Err()
	case confirm, ok := <-s.confirms:
		// The driver's synchronous dispatch enqueues basic.return before ACK. A
		// select can choose either when both are ready: explicitly drain returns
		// before accepting this ACK, including a closed return stream.
		select {
		case ret, open := <-s.returns:
			return s.returned(ret, open, eventID)
		default:
		}
		select {
		case cause := <-s.closed:
			return brokerClosed(cause)
		default:
		}
		select {
		case cause := <-s.connectionClosed:
			return brokerClosed(cause)
		default:
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !ok || !confirm.Ack || confirm.DeliveryTag != seq {
			return errUncertain
		}
		return nil
	}
}

// Close aborts the transport rather than waiting for an AMQP close handshake.
// It is bounded, idempotent, and clears the session; a later Publish dials anew.
func (p *Publisher) Close() error {
	s := p.session
	p.session = nil
	if s != nil {
		if err := s.socket.Close(); err != nil {
			return errors.New("rabbitmq: transport close failed")
		}
	}
	return nil
}
