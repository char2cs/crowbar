package console

import (
	"context"
	"fmt"
	"time"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/core/logring"
)

const (
	logWriteTimeout = 10 * time.Second
	logReadLimit    = 1024
	readyType       = "ready"
	closeMessage    = "console: close the log socket"
	resetKey        = "reset"
)

type logSession struct {
	conn   *websocket.Conn
	stream logring.Stream
}

func newLogSession(
	conn *websocket.Conn,
	stream logring.Stream,
) *logSession {
	return &logSession{conn: conn, stream: stream}
}

func (s *logSession) run() {
	defer s.release()

	gone := s.watch()
	if err := s.replay(); err != nil {
		return
	}
	for s.follow(gone) {
	}
}

func (s *logSession) release() {
	s.stream.Close()
	response.CloseLogged(context.Background(), closeMessage, s.conn)
}

func (s *logSession) replay() error {
	snap := s.stream.Snapshot()
	if err := s.sendAll(snap.Records); err != nil {
		return err
	}
	return s.send(readyFrame(snap))
}

func readyFrame(
	snap logring.Snapshot,
) (
	ready map[string]any,
) {
	ready = map[string]any{"type": readyType, "seq": snap.Seq}
	if snap.Reset {
		ready[resetKey] = true
	}
	return ready
}

func (s *logSession) sendAll(
	records []logring.Record,
) error {
	for _, rec := range records {
		if err := s.send(rec); err != nil {
			return err
		}
	}
	return nil
}

func (s *logSession) follow(
	gone <-chan struct{},
) bool {
	select {
	case rec, open := <-s.stream.Live():
		return open && s.send(rec) == nil
	case <-gone:
		return false
	}
}

func (s *logSession) send(
	frame any,
) error {
	if err := s.conn.SetWriteDeadline(time.Now().Add(logWriteTimeout)); err != nil {
		return fmt.Errorf("console: log socket: write deadline: %w", err)
	}
	return s.conn.WriteJSON(frame)
}

func (s *logSession) watch() (gone chan struct{}) {
	gone = make(chan struct{})
	s.conn.SetReadLimit(logReadLimit)
	go s.discardUntilClosed(gone)
	return gone
}

func (s *logSession) discardUntilClosed(
	gone chan<- struct{},
) {
	defer close(gone)
	for s.discardNext() {
	}
}

func (s *logSession) discardNext() bool {
	_, _, err := s.conn.NextReader()
	return err == nil
}
