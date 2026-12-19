package session

import (
	"errors"
	"log/slog"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/internal/tty"
)

func (s *Session) Kill() {
	s.closeLive()
	s.shutdown()
	s.loops.Wait()
}

func (s *Session) closeLive() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ptmx == nil {
		return
	}
	s.killChild()
	tty.Close(s.ptmx)
	s.ptmx = nil
}

func (s *Session) killChild() {
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}
	s.killForeground()
	if err := tty.Kill(s.cmd.Process); err != nil {
		slog.Warn("terminal: kill: child not signalled", "session", s.id, "err", err)
	}
}

func (s *Session) killForeground() {
	fg, shell, ok := s.foregroundGroups()
	if !ok || fg == shell {
		return
	}
	if err := unix.Kill(-fg, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		slog.Warn("terminal: kill: foreground group not signalled", "session", s.id, "err", err)
	}
}

func (s *Session) Terminate(grace time.Duration) {
	proc, live := s.liveProcess()
	if !live {
		s.shutdown()
		return
	}
	if proc == nil || tty.Terminate(proc) != nil {
		s.Kill()
		return
	}
	select {
	case <-s.done:
	case <-time.After(grace):
		s.Kill()
	}
}

func (s *Session) liveProcess() (
	proc *os.Process,
	live bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ptmx == nil {
		return nil, false
	}
	if s.cmd != nil {
		proc = s.cmd.Process
	}
	return proc, true
}

func (s *Session) shutdown() {
	s.once.Do(func() {
		code := tty.Reap(s.cmd)

		s.mu.Lock()
		defer s.mu.Unlock()

		s.exitCode = code
		s.closeEndedPTYLocked()
		if s.model.Live() {
			s.model.Close()
		}
		close(s.done)
		s.hub.CloseAll()
	})
}

func (s *Session) closeEndedPTYLocked() {
	if s.ptmx == nil {
		s.stopEmitTimerLocked()
		return
	}
	s.flushPendingEmitLocked()
	tty.Close(s.ptmx)
	s.ptmx = nil
}

func (s *Session) IdleSuspendable() bool {
	return s.suspendable(s.isIdleLocked)
}

func (s *Session) ForceSuspendable() bool {
	return s.suspendable(always)
}

func always() bool {
	return true
}

func (s *Session) suspendable(
	ready func() bool,
) bool {
	if s.command {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hub.Len() == 0 && ready()
}

func (s *Session) checkForegroundResetLocked() {
	if !s.hasProcess() || !s.model.Live() {
		return
	}
	fg, shellPgid, ok := s.foregroundGroups()
	if !ok {
		return
	}
	if fg == shellPgid && s.lastForegroundPgid != shellPgid {
		s.mutateModelLocked(s.model.OnForegroundReset)
		s.dirty = true
		s.lastBlob = nil
	}
	s.lastForegroundPgid = fg
}

func (s *Session) foregroundGroups() (
	foreground int,
	shell int,
	ok bool,
) {
	foreground, err := s.foregroundPgid(s.ptmx)
	if err != nil {
		return 0, 0, false
	}
	shell, err = s.pgidOf(s.cmd.Process.Pid)
	if err != nil {
		return 0, 0, false
	}
	return foreground, shell, true
}

func (s *Session) latchForeground() {
	if pgid, err := s.pgidOf(s.cmd.Process.Pid); err == nil {
		s.lastForegroundPgid = pgid
	}
}

func (s *Session) hasProcess() bool {
	hasCommand := s.cmd != nil && s.cmd.Process != nil
	return s.ptmx != nil && hasCommand
}

func (s *Session) isIdleLocked() bool {
	if !s.hasProcess() {
		return false
	}
	fg, shellPgid, ok := s.foregroundGroups()
	return ok && fg == shellPgid
}
