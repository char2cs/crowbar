package extkit

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/gorilla/websocket"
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

type HarnessStream struct {
	conn *websocket.Conn
}

func (s *HarnessSession) OpenStream(
	ctx context.Context,
) (
	stream *HarnessStream,
	err error,
) {
	dialer := &websocket.Dialer{NetDialContext: s.client.dial}
	conn, response, err := dialer.DialContext(ctx, streamURL, nil)
	if err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}
	if err = response.Body.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("open stream: %w", err), conn.Close())
	}
	return &HarnessStream{conn: conn}, nil
}

func (s *HarnessStream) Subscribe(
	scope string,
) error {
	frame := map[string]string{opKey: subscribeOp, scopeKey: scope}
	if err := s.conn.WriteJSON(frame); err != nil {
		return fmt.Errorf("subscribe %s: %w", scope, err)
	}
	return nil
}

func (s *HarnessStream) ReadUntil(
	ctx context.Context,
	event string,
) (
	frame HarnessFrame,
	err error,
) {
	deadline, bounded := ctx.Deadline()
	if !bounded {
		deadline = time.Now().Add(defaultWindow)
	}
	if err = s.conn.SetReadDeadline(deadline); err != nil {
		return HarnessFrame{}, fmt.Errorf("read until %q: %w", event, err)
	}
	for ctx.Err() == nil {
		frame, err = s.next()
		if err != nil {
			return HarnessFrame{}, readFailure(event, err)
		}
		if frame.Is(event) {
			return frame, nil
		}
	}
	return HarnessFrame{}, fmt.Errorf("read until %q: %w", event, ctx.Err())
}

func (s *HarnessStream) AwaitFrame(
	ctx context.Context,
) error {
	frame, err := s.NextFrame(ctx)
	if err != nil {
		return err
	}
	if frame.Is(closedFrame) {
		return fmt.Errorf("await frame: %w", ErrSubscriptionRefused)
	}
	return nil
}

func (s *HarnessStream) NextFrame(
	ctx context.Context,
) (
	frame HarnessFrame,
	err error,
) {
	deadline, bounded := ctx.Deadline()
	if !bounded {
		deadline = time.Now().Add(defaultWindow)
	}
	if err = s.conn.SetReadDeadline(deadline); err != nil {
		return HarnessFrame{}, fmt.Errorf("await frame: %w", err)
	}
	frame, err = s.next()
	if err != nil {
		return HarnessFrame{}, readFailure("any frame", err)
	}
	return frame, nil
}

func (s *HarnessStream) Close() error {
	return s.conn.Close()
}

func (s *HarnessStream) next() (
	frame HarnessFrame,
	err error,
) {
	for {
		kind, raw, readErr := s.conn.ReadMessage()
		if readErr != nil {
			return HarnessFrame{}, readErr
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
