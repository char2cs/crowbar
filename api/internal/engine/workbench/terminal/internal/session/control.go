package session

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/tty"
)

func (s *Session) Attach() (
	<-chan frame.Output,
	error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	select {
	case <-s.done:
		return nil, fmt.Errorf("session: attach: session %s is dead", s.id)
	default:
	}

	cl := frame.NewClient()
	if s.model.Live() {
		s.queueSnapshotLocked(cl)
	}
	s.hub.Add(cl)
	return cl.Frames(), nil
}

func (s *Session) queueSnapshotLocked(
	cl *frame.Client,
) {
	s.checkForegroundResetLocked()
	s.flushPendingEmitLocked()
	if redraw := s.serializeLocked(); len(redraw) > 0 {
		cl.Queue(frame.Output{SessionID: s.id, Data: redraw, Snapshot: true})
	}
	s.primeLocked()
}

func (s *Session) Detach(
	ch <-chan frame.Output,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hub.Detach(ch)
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
	mode palette.Mode,
) error {
	if !s.applyTheme(bg, fg, mode) {
		return nil
	}
	return s.Write(palette.NotifySequence(mode))
}

func (s *Session) applyTheme(
	bg color.Color,
	fg color.Color,
	mode palette.Mode,
) (notify bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	themed, ok := s.model.Input.(capability.ThemeAware)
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

func (s *Session) Resize(
	cols uint16,
	rows uint16,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ptmx == nil {
		return fmt.Errorf("session: resize: session not live")
	}
	if err := tty.Resize(s.ptmx, cols, rows); err != nil {
		return fmt.Errorf("session: resize: %w", err)
	}
	if int(cols) == s.cols && int(rows) == s.rows {
		return nil
	}
	s.cols, s.rows = int(cols), int(rows)
	drawn := s.fromCursorLocked()
	s.mutateModelLocked(func() { s.model.Resize(int(cols), int(rows)) })
	s.unfinished = s.unfinished || drawn != s.fromCursorLocked()
	s.emitter.Invalidate()
	s.dirty = true
	s.lastBlob = nil
	if s.hub.Len() > 0 {
		s.settleEmitLocked()
	}
	return nil
}

func (s *Session) fromCursorLocked() string {
	reader, ok := s.model.Input.(capability.ScreenStateReader)
	if !ok {
		return ""
	}
	shown := reader.ScreenState()
	rows := strings.Split(shown.Text, "\n")
	return strings.TrimRight(strings.Join(rows[min(shown.CursorRow, len(rows)):], "\n"), "\n")
}
