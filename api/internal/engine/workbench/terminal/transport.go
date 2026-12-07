package terminal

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
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	FrameOutput   byte = 0
	FrameSnapshot byte = 1

	exitMessageType   = "exit"
	resizeMessageType = "resize"
	themeMessageType  = "theme"
)

func (e *Engine) Attach(
	ctx context.Context,
	sessionID string,
	reader InputReader,
	writer OutputWriter,
) error {
	ent, ok := e.lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: attach: %w: %s", ErrSessionNotFound, sessionID)
	}
	s, frames, err := e.join(ctx, ent, sessionID)
	if err != nil {
		return refuse(writer, s, err)
	}
	writeDone := make(chan struct{})
	go e.writePump(writer, frames, ent, s, writeDone)
	e.readPump(ctx, reader, s)
	s.Detach(frames)
	<-writeDone
	e.persistOnDetach(ctx, ent, s)
	return nil
}

func (e *Engine) join(
	ctx context.Context,
	ent *sessionEntry,
	sessionID string,
) (
	s *session.Session,
	frames <-chan session.OutputFrame,
	err error,
) {
	ent.mu.Lock()
	defer ent.mu.Unlock()
	if ent.state == stateSuspended {
		effects, restoreErr := e.restoreLocked(ctx, ent)
		runEffects(effects)
		if restoreErr != nil {
			return nil, nil, fmt.Errorf("terminal: attach: %w", restoreErr)
		}
	}
	if ent.state != stateLive {
		return nil, nil, fmt.Errorf("terminal: attach: %w: %s", ErrSessionNotFound, sessionID)
	}
	s = ent.sess.Load()
	frames, err = s.Attach()
	if err != nil {
		return s, nil, fmt.Errorf("terminal: attach: %w", err)
	}
	return s, frames, nil
}

func refuse(
	writer OutputWriter,
	s *session.Session,
	cause error,
) error {
	if s == nil {
		return cause
	}
	return errors.Join(cause, writeExit(writer, s.ExitCode()), writer.Close())
}

func exitStatus(
	ent *sessionEntry,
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
	ent.mu.Lock()
	suspended := ent.state == stateSuspended
	ent.mu.Unlock()
	return s.ExitCode(), !suspended
}

func writeExit(
	writer OutputWriter,
	code int,
) error {
	payload, err := json.Marshal(exitMessage{Type: exitMessageType, Code: code})
	if err != nil {
		return fmt.Errorf("terminal: encode exit frame: %w", err)
	}
	return writeFrame(writer, websocket.TextMessage, payload)
}

func writeFrame(
	writer OutputWriter,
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

func (e *Engine) writePump(
	writer OutputWriter,
	frames <-chan session.OutputFrame,
	ent *sessionEntry,
	s *session.Session,
	done chan<- struct{},
) {
	defer safego.Recover("terminal.writePump")
	defer func() {
		warnUnlessClosed("terminal: write pump: close conn", writer.Close())
		close(done)
	}()
	coalescer := newFrameCoalescer(frames)
	for {
		payload, ok := coalescer.next()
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

func (e *Engine) readPump(
	ctx context.Context,
	reader InputReader,
	s *session.Session,
) {
	for {
		_, raw, err := reader.ReadMessage()
		if err != nil {
			return
		}
		var message inputMessage
		if json.Unmarshal(raw, &message) != nil {
			continue
		}
		e.dispatch(ctx, s, message)
	}
}

func (e *Engine) dispatch(
	ctx context.Context,
	s *session.Session,
	message inputMessage,
) {
	var err error
	switch message.Type {
	case resizeMessageType:
		err = s.Resize(message.Cols, message.Rows)
	case themeMessageType:
		err = e.applyTheme(ctx, s, message)
	default:
		err = s.Write([]byte(message.Data))
	}
	if err != nil {
		slog.Warn("terminal: input dropped", "session", s.ID(), "type", message.Type, "err", err)
	}
}

func (e *Engine) applyTheme(
	ctx context.Context,
	s *session.Session,
	message inputMessage,
) error {
	hostErr := e.SetHostTheme(ctx, Theme{Background: message.Bg, Foreground: message.Fg})
	sessionErr := s.SetTheme(parseHexColor(message.Bg), parseHexColor(message.Fg), modeOf(message))
	return errors.Join(hostErr, sessionErr)
}

func modeOf(
	message inputMessage,
) session.ThemeMode {
	if message.Dark {
		return session.ThemeDark
	}
	return session.ThemeLight
}
