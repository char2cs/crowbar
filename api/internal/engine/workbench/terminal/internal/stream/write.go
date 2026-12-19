package stream

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/wire"
)

const writeWait = 10 * time.Second

func writeExit(
	writer wire.Writer,
	code int,
) error {
	payload, err := json.Marshal(wire.Exit{Type: wire.ExitType, Code: code})
	if err != nil {
		return fmt.Errorf("terminal: encode exit frame: %w", err)
	}
	return writeFrame(writer, websocket.TextMessage, payload)
}

func writeFrame(
	writer wire.Writer,
	messageType int,
	payload []byte,
) error {
	if err := writer.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
		return fmt.Errorf("terminal: set write deadline: %w", err)
	}
	if err := writer.WriteMessage(messageType, payload); err != nil {
		return fmt.Errorf("terminal: write message: %w", err)
	}
	return nil
}

func warnUnlessClosed(
	message string,
	err error,
) {
	closed := errors.Is(err, net.ErrClosed) || errors.Is(err, os.ErrClosed)
	if err != nil && !closed {
		slog.Warn(message, "err", err)
	}
}

func (st *Stream) writePump(
	writer wire.Writer,
	frames <-chan frame.Output,
	ent *entry.Entry,
	s *session.Session,
	done chan<- struct{},
) {
	defer safego.Recover("terminal.writePump")
	defer func() {
		warnUnlessClosed("terminal: write pump: close conn", writer.Close())
		close(done)
	}()
	coalescer := frame.NewCoalescer(frames)
	for {
		payload, ok := coalescer.Next()
		if !ok {
			break
		}
		err := writeFrame(writer, websocket.BinaryMessage, payload)
		warnUnlessClosed("terminal: write pump: client write failed", err)
		if err != nil {
			return
		}
	}
	if code, exited := exitStatus(ent, s); exited {
		warnUnlessClosed("terminal: write pump: exit frame not delivered", writeExit(writer, code))
	}
}
