package client

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client/internal/capture"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	opKey       = "op"
	subscribeOp = "sub"
	scopeKey    = "scope"
)

var ErrEventNotSeen = errors.New("client: event did not arrive before the deadline")

type Stream struct {
	conn    *websocket.Conn
	capture *capture.Capture
}

func OpenStream(
	ctx context.Context,
	paired *Paired,
	request binding.Request,
	capturePath string,
) (
	stream *Stream,
	err error,
) {
	capture, err := capture.OpenCapture(capturePath)
	if err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}
	header := http.Header{}
	paired.Authorize(header)
	conn, res, err := paired.Endpoint().Dialer().DialContext(ctx, paired.Endpoint().WebSocketURL(request.Path), header)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open stream: %w", err), capture.Close())
	}
	if res != nil {
		err = res.Body.Close()
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open stream: %w", err), conn.Close(), capture.Close())
	}
	return &Stream{conn: conn, capture: capture}, nil
}

func (s *Stream) Send(
	frame any,
) error {
	if err := s.conn.WriteJSON(frame); err != nil {
		return fmt.Errorf("send frame: %w", err)
	}
	return nil
}

func (s *Stream) Subscribe(
	scope string,
) error {
	return s.Send(map[string]string{opKey: subscribeOp, scopeKey: scope})
}

func (s *Stream) ReadUntil(
	ctx context.Context,
	event string,
	deadline time.Time,
) (
	frame Frame,
	err error,
) {
	if limit, bounded := ctx.Deadline(); bounded && limit.Before(deadline) {
		deadline = limit
	}
	if err = s.conn.SetReadDeadline(deadline); err != nil {
		return Frame{}, fmt.Errorf("read until %q: %w", event, err)
	}
	for ctx.Err() == nil {
		frame, err = s.next()
		if err != nil {
			return Frame{}, s.readFailure(ctx, event, err)
		}
		if frame.Is(event) {
			return frame, nil
		}
	}
	return Frame{}, fmt.Errorf("read until %q: %w", event, ctx.Err())
}

func (s *Stream) Read(
	ctx context.Context,
	deadline time.Time,
) (
	frame Frame,
	err error,
) {
	if limit, bounded := ctx.Deadline(); bounded && limit.Before(deadline) {
		deadline = limit
	}
	if err = s.conn.SetReadDeadline(deadline); err != nil {
		return Frame{}, fmt.Errorf("read frame: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return Frame{}, fmt.Errorf("read frame: %w", err)
	}
	frame, err = s.next()
	if err != nil {
		return Frame{}, s.readFailure(ctx, "any frame", err)
	}
	return frame, nil
}

func (s *Stream) Close() error {
	return errors.Join(s.conn.Close(), s.capture.Close())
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
		if kind != websocket.TextMessage {
			continue
		}
		if err = s.capture.Record(raw); err != nil {
			return Frame{}, err
		}
		return ParseFrame(raw)
	}
}

func (s *Stream) readFailure(
	ctx context.Context,
	event string,
	err error,
) error {
	if ctx.Err() != nil {
		return fmt.Errorf("read until %q: %w", event, ctx.Err())
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("read until %q: %w", event, ErrEventNotSeen)
	}
	return fmt.Errorf("read until %q: %w", event, err)
}
