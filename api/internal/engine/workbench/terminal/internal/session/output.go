package session

import (
	"bytes"
	"log/slog"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/sequence"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/tty"
)

const (
	minEmitInterval          = 8 * time.Millisecond
	resizeSettle             = 50 * time.Millisecond
	foregroundSampleInterval = 250 * time.Millisecond
	pumpReadBufferBytes      = 64 * 1024
	pumpComponentName        = "terminal.session.pump"
)

func (s *Session) pumpStep(chunk []byte) {
	path, ok := sequence.LastOSC7(chunk)
	s.mu.Lock()
	defer s.mu.Unlock()
	if ok {
		s.cwd = path
	}
	s.writeModelLocked(chunk)
	s.scheduleEmitLocked()
	s.dirty = true
	if now := time.Now(); now.Sub(s.lastFgSampleAt) >= foregroundSampleInterval {
		s.lastFgSampleAt = now
		s.sampleForegroundLocked()
	}
	s.notifyPumpLocked()
}

func (s *Session) notifyPumpLocked() {
	select {
	case s.pumpNotify <- struct{}{}:
	default:
	}
}

func (s *Session) pump() {
	defer s.loops.Done()
	defer safego.Recover(pumpComponentName)
	defer s.shutdown()

	s.mu.Lock()
	ptmx := s.ptmx
	s.mu.Unlock()
	if ptmx == nil {
		return
	}
	s.readLoop(ptmx)
}

func (s *Session) readLoop(
	ptmx *os.File,
) {
	buf := make([]byte, pumpReadBufferBytes)
	for {
		n, err := ptmx.Read(buf)
		if n > 0 {
			s.pumpStep(bytes.Clone(buf[:n]))
		}
		if err != nil {
			s.logReadEnd(err)
			return
		}
	}
}

func (s *Session) logReadEnd(
	err error,
) {
	if tty.IsNormalClose(err) {
		return
	}
	slog.Error("terminal: pump error", "component", "terminal", "session", s.id, "err", err)
}

func (s *Session) resetModelLocked() {
	s.modelPanics++
	old := s.model
	s.model, s.serializer = s.renderer.NewScreen(s.cols, s.rows, s.scrollback)
	if s.replySink != nil {
		s.model.SetResponseSink(s.replySink)
	}
	s.emitter.Invalidate()
	s.dirty = true
	s.lastBlob = nil
	s.unfinished = false
	s.screenMovedLocked()
	if old.Live() {
		s.closeCorrupt(old)
	}
	slog.Error("terminal: model panic recovered; screen model rebuilt", "component", "terminal", "session", s.id)
}

func (s *Session) closeCorrupt(
	old screen.Screen,
) {
	defer func() {
		if r := recover(); r != nil {
			slog.Warn("terminal: closing the corrupt screen model panicked", "component", "terminal", "session", s.id, "panic", r)
		}
	}()
	old.Close()
}

func (s *Session) scheduleEmitLocked() {
	if s.emitTimer != nil {
		return
	}
	if s.now().Sub(s.lastEmitAt) >= minEmitInterval {
		s.lastEmitAt = s.now()
		s.emitFrameLocked()
		return
	}
	s.armEmitTimerLocked(minEmitInterval - s.now().Sub(s.lastEmitAt))
}

func (s *Session) settleEmitLocked() {
	s.stopEmitTimerLocked()
	s.armEmitTimerLocked(resizeSettle)
}

func (s *Session) armEmitTimerLocked(
	delay time.Duration,
) {
	var t *time.Timer
	t = time.AfterFunc(delay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.emitDueLocked(t)
	})
	s.emitTimer = t
}

func (s *Session) emitDueLocked(t *time.Timer) {
	if s.emitTimer != t {
		return
	}
	s.emitTimer = nil
	select {
	case <-s.done:
		return
	default:
	}
	s.lastEmitAt = s.now()
	s.emitFrameLocked()
}

func (s *Session) stopEmitTimerLocked() {
	if s.emitTimer != nil {
		s.emitTimer.Stop()
		s.emitTimer = nil
	}
}

func (s *Session) flushPendingEmitLocked() {
	if s.emitTimer == nil {
		return
	}
	s.stopEmitTimerLocked()
	s.lastEmitAt = s.now()
	s.emitFrameLocked()
}

func (s *Session) emitFrameLocked() {
	data, needKeyframe := s.emitLocked()
	if needKeyframe {
		s.emitKeyframeLocked()
		return
	}
	if len(data) > 0 {
		s.hub.Broadcast(frame.Output{SessionID: s.id, Data: data})
	}
}

func (s *Session) emitKeyframeLocked() {
	redraw := s.serializeLocked()
	if len(redraw) == 0 {
		return
	}
	s.hub.Broadcast(frame.Output{SessionID: s.id, Data: redraw, Snapshot: true})
	s.primeLocked()
}

func (s *Session) emitLocked() (
	data []byte,
	needKeyframe bool,
) {
	defer func() {
		if r := recover(); r != nil {
			s.resetModelLocked()
			data, needKeyframe = nil, true
		}
	}()
	return s.emitter.Emit(s.model)
}

func (s *Session) primeLocked() {
	defer s.resetOnPanicLocked()
	s.emitter.Prime(s.model)
}

func (s *Session) writeModelLocked(chunk []byte) {
	defer s.resetOnPanicLocked()
	if s.model.Live() {
		s.model.Write(chunk)
		s.unfinished = s.halfDrawnLocked()
		s.screenMovedLocked()
	}
}

func (s *Session) serializeLocked() []byte {
	if redraw, ok := s.trySerializeLocked(); ok {
		return redraw
	}
	s.resetModelLocked()
	redraw, _ := s.trySerializeLocked()
	return redraw
}

func (s *Session) trySerializeLocked() (
	redraw []byte,
	ok bool,
) {
	defer func() {
		if r := recover(); r != nil {
			redraw, ok = nil, false
		}
	}()
	return s.serializer.Serialize(s.model), true
}

func (s *Session) mutateModelLocked(fn func()) {
	defer s.resetOnPanicLocked()
	fn()
	s.screenMovedLocked()
}

func (s *Session) halfDrawnLocked() bool {
	drawing, ok := s.model.Input.(capability.Unfinished)
	return (ok && drawing.Unfinished()) || (s.ptmx != nil && s.outputReady(s.ptmx))
}

func (s *Session) screenMovedLocked() {
	s.screenGen++
	if s.screenMoved != nil && !s.unfinished {
		close(s.screenMoved)
		s.screenMoved = nil
	}
}

func (s *Session) resetOnPanicLocked() {
	if r := recover(); r != nil {
		s.resetModelLocked()
	}
}
