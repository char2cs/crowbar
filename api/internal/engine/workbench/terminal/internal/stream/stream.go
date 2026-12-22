package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/wire"
)

type Stream struct {
	reg      *registry.Registry
	restorer Restorer
	detacher Detacher
	themer   Themer
}

func New(
	reg *registry.Registry,
	restorer Restorer,
	detacher Detacher,
	themer Themer,
) *Stream {
	return &Stream{reg: reg, restorer: restorer, detacher: detacher, themer: themer}
}

func (st *Stream) Attach(
	ctx context.Context,
	sessionID string,
	reader wire.Reader,
	writer wire.Writer,
) error {
	ent, ok := st.reg.Lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: attach: %w: %s", domainterminal.ErrSessionNotFound, sessionID)
	}
	s, frames, err := st.join(ctx, ent, sessionID)
	if err != nil {
		return refuse(writer, s, err)
	}
	writeDone := make(chan struct{})
	go st.writePump(writer, frames, ent, s, writeDone)
	st.readPump(ctx, reader, s)
	s.Detach(frames)
	<-writeDone
	st.detacher.OnDetach(ctx, ent, s)
	return nil
}

func (st *Stream) join(
	ctx context.Context,
	ent *entry.Entry,
	sessionID string,
) (
	s *session.Session,
	frames <-chan frame.Output,
	err error,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	if ent.State == entry.Suspended {
		effects, restoreErr := st.restorer.Restore(ctx, ent)
		lifecycle.Run(effects)
		if restoreErr != nil {
			return nil, nil, fmt.Errorf("terminal: attach: %w", restoreErr)
		}
	}
	if ent.State != entry.Live {
		return nil, nil, fmt.Errorf("terminal: attach: %w: %s", domainterminal.ErrSessionNotFound, sessionID)
	}
	s = ent.Live()
	frames, err = s.Attach()
	if err != nil {
		return s, nil, fmt.Errorf("terminal: attach: %w", err)
	}
	return s, frames, nil
}

func refuse(
	writer wire.Writer,
	s *session.Session,
	cause error,
) error {
	if s == nil {
		return cause
	}
	return errors.Join(cause, writeExit(writer, s.ExitCode()), writer.Close())
}

func exitStatus(
	ent *entry.Entry,
	s *session.Session,
) (
	code int,
	exited bool,
) {
	select {
	case <-s.Done():
	default:
		return 0, false
	}
	ent.Mu.Lock()
	suspended := ent.State == entry.Suspended
	ent.Mu.Unlock()
	return s.ExitCode(), !suspended
}

func (st *Stream) readPump(
	ctx context.Context,
	reader wire.Reader,
	s *session.Session,
) {
	for {
		_, raw, err := reader.ReadMessage()
		if err != nil {
			return
		}
		var message wire.Input
		if json.Unmarshal(raw, &message) != nil {
			continue
		}
		st.dispatch(ctx, s, message)
	}
}

func (st *Stream) dispatch(
	ctx context.Context,
	s *session.Session,
	message wire.Input,
) {
	var err error
	switch message.Type {
	case wire.ResizeType:
		err = s.Resize(message.Cols, message.Rows)
	case wire.ThemeType:
		err = st.applyTheme(ctx, s, message)
	default:
		err = s.Write([]byte(message.Data))
	}
	if err != nil {
		slog.Warn("terminal: input dropped", "session", s.ID(), "type", message.Type, "err", err)
	}
}

func (st *Stream) applyTheme(
	ctx context.Context,
	s *session.Session,
	message wire.Input,
) error {
	hostErr := st.themer.Set(ctx, palette.Theme{Background: message.Bg, Foreground: message.Fg})
	sessionErr := s.SetTheme(palette.ParseHex(message.Bg), palette.ParseHex(message.Fg), modeOf(message))
	return errors.Join(hostErr, sessionErr)
}

func modeOf(
	message wire.Input,
) palette.Mode {
	if message.Dark {
		return palette.Dark
	}
	return palette.Light
}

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
