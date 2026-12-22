package stream

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

const (
	streamURL     = "ws://crowbar.local/v1/stream"
	opKey         = "op"
	subscribeOp   = "sub"
	scopeKey      = "scope"
	closedFrame   = "closed"
	defaultWindow = 30 * time.Second
)

var ErrSubscriptionRefused = errors.New("extkit: the engine refused the subscription")

var ErrEventNotSeen = errors.New("extkit: event did not arrive before the deadline")

type Stream struct {
	conn *websocket.Conn
}

func OpenStream(
	ctx context.Context,
	s *session.Session,
) (
	feed *Stream,
	err error,
) {
	dialer := &websocket.Dialer{NetDialContext: s.Client().Dial}
	conn, response, err := dialer.DialContext(ctx, streamURL, nil)
	if err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}
	if err = response.Body.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("open stream: %w", err), conn.Close())
	}
	return &Stream{conn: conn}, nil
}

func (s *Stream) Subscribe(
	scope string,
) error {
	frame := map[string]string{opKey: subscribeOp, scopeKey: scope}
	if err := s.conn.WriteJSON(frame); err != nil {
		return fmt.Errorf("subscribe %s: %w", scope, err)
	}
	return nil
}

func (s *Stream) ReadUntil(
	ctx context.Context,
	event string,
) (
	frame Frame,
	err error,
) {
	deadline, bounded := ctx.Deadline()
	if !bounded {
		deadline = time.Now().Add(defaultWindow)
	}
	if err = s.conn.SetReadDeadline(deadline); err != nil {
		return Frame{}, fmt.Errorf("read until %q: %w", event, err)
	}
	for ctx.Err() == nil {
		frame, err = s.next()
		if err != nil {
			return Frame{}, readFailure(event, err)
		}
		if frame.Is(event) {
			return frame, nil
		}
	}
	return Frame{}, fmt.Errorf("read until %q: %w", event, ctx.Err())
}

func (s *Stream) AwaitFrame(
	ctx context.Context,
) error {
	_, err := s.NextFrame(ctx)
	return err
}

func (s *Stream) NextFrame(
	ctx context.Context,
) (
	frame Frame,
	err error,
) {
	deadline, bounded := ctx.Deadline()
	if !bounded {
		deadline = time.Now().Add(defaultWindow)
	}
	if err = s.conn.SetReadDeadline(deadline); err != nil {
		return Frame{}, fmt.Errorf("await frame: %w", err)
	}
	frame, err = s.next()
	if err != nil {
		return Frame{}, readFailure("any frame", err)
	}
	if frame.Is(closedFrame) {
		return Frame{}, fmt.Errorf("next frame: %w", ErrSubscriptionRefused)
	}
	return frame, nil
}

func (s *Stream) Close() error {
	return s.conn.Close()
}

func (s *Stream) next() (
	frame Frame,
	err error,
) {
	for {
		kind, raw, readErr := s.conn.ReadMessage()
		if readErr != nil {
			return Frame{}, readErr
		}
		if kind == websocket.TextMessage {
			return ParseFrame(raw)
		}
	}
}

func readFailure(
	event string,
	err error,
) error {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("read until %q: %w", event, ErrEventNotSeen)
	}
	return fmt.Errorf("read until %q: %w", event, err)
}
