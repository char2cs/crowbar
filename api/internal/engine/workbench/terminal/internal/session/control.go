package session

import (
	"fmt"
	"image/color"

	"github.com/creack/pty"
)

const (
	clientSendBuf    = 256
	themeNotifyDark  = "\x1b[?997;1n"
	themeNotifyLight = "\x1b[?997;2n"
)

func (s *Session) Attach() (
	<-chan OutputFrame,
	error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	select {
	case <-s.done:
		return nil, fmt.Errorf("session: attach: session %s is dead", s.id)
	default:
	}

	cl := &client{send: make(chan OutputFrame, clientSendBuf)}
	if s.model.live() {
		s.queueSnapshotLocked(cl)
	}
	s.clients[cl] = struct{}{}
	return cl.send, nil
}

func (s *Session) queueSnapshotLocked(
	cl *client,
) {
	s.checkForegroundResetLocked()
	s.flushPendingEmitLocked()
	if redraw := s.serializeLocked(); len(redraw) > 0 {
		cl.send <- OutputFrame{SessionID: s.id, Data: redraw, Snapshot: true}
	}
	s.primeLocked()
}

func (s *Session) Detach(
	ch <-chan OutputFrame,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for cl := range s.clients {
		if ch == (<-chan OutputFrame)(cl.send) {
			delete(s.clients, cl)
			close(cl.send)
			return
		}
	}
}

func (s *Session) Write(
	data []byte,
) error {
	s.mu.Lock()
	ptmx := s.ptmx
	s.mu.Unlock()
	if ptmx == nil {
		return fmt.Errorf("session: write: session not live")
	}
	if _, err := ptmx.Write(data); err != nil {
		return fmt.Errorf("session: write: %w", err)
	}
	return nil
}

func (s *Session) SetTheme(
	bg color.Color,
	fg color.Color,
	mode ThemeMode,
) error {
	if !s.applyTheme(bg, fg, mode) {
		return nil
	}
	return s.Write(themeNotifySeq(mode))
}

func (s *Session) applyTheme(
	bg color.Color,
	fg color.Color,
	mode ThemeMode,
) (notify bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	themed, ok := s.model.Input.(ThemeAware)
	if !ok {
		return false
	}
	var subscribed bool
	s.mutateModelLocked(func() {
		themed.SetDefaultColors(bg, fg)
		subscribed = themed.ThemeNotifyEnabled()
	})
	notify = subscribed && (!s.themeEmitted || s.themeEmittedMode != mode)
	if notify {
		s.themeEmitted = true
		s.themeEmittedMode = mode
	}
	return notify
}

func themeNotifySeq(
	mode ThemeMode,
) []byte {
	if mode == ThemeDark {
		return []byte(themeNotifyDark)
	}
	return []byte(themeNotifyLight)
}

func (s *Session) Resize(
	cols uint16,
	rows uint16,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ptmx == nil {
		return fmt.Errorf("session: resize: session not live")
	}
	if err := pty.Setsize(s.ptmx, &pty.Winsize{Cols: cols, Rows: rows}); err != nil {
		return fmt.Errorf("session: resize: %w", err)
	}
	if int(cols) == s.cols && int(rows) == s.rows {
		return nil
	}
	s.cols, s.rows = int(cols), int(rows)
	s.mutateModelLocked(func() { s.model.Resize(int(cols), int(rows)) })
	s.emitter.Invalidate()
	s.dirty = true
	s.lastBlob = nil
	if len(s.clients) > 0 {
		s.settleEmitLocked()
	}
	return nil
}
