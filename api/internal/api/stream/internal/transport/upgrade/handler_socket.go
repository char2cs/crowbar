package upgrade

import (
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

type handlerSocket struct {
	*websocket.Conn
	write time.Duration
}

func (s handlerSocket) WriteJSON(
	v any,
) (
	err error,
) {
	if err := s.SetWriteDeadline(time.Now().Add(s.write)); err != nil {
		return fmt.Errorf("stream: write deadline: %w", err)
	}
	if err := s.Conn.WriteJSON(v); err != nil {
		return fmt.Errorf("stream: write: %w", err)
	}
	return nil
}

func (s handlerSocket) CloseWith(
	code int,
	reason string,
) (
	err error,
) {
	msg := websocket.FormatCloseMessage(code, reason)
	werr := s.WriteControl(websocket.CloseMessage, msg, time.Now().Add(s.write))
	if err := s.Close(); err != nil {
		return fmt.Errorf("stream: close %d: %w", code, err)
	}
	if werr != nil {
		return fmt.Errorf("stream: close frame %d: %w", code, werr)
	}
	return nil
}
