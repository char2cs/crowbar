package session

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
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
	closePTY(s.ptmx)
	s.ptmx = nil
}

func (s *Session) killChild() {
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}
	s.killForeground()
	if err := killSignal(s.cmd.Process); err != nil {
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

func closePTY(ptmx *os.File) {
	if err := ptmx.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		slog.Warn("terminal: close pty", "err", err)
	}
}

func (s *Session) Terminate(grace time.Duration) {
	proc, live := s.liveProcess()
	if !live {
		s.shutdown()
		return
	}
	if proc == nil || terminateSignal(proc) != nil {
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
		code := reap(s.cmd)

		s.mu.Lock()
		defer s.mu.Unlock()

		s.exitCode = code
		s.closeEndedPTYLocked()
		if s.model.live() {
			s.model.Close()
		}
		close(s.done)
		for cl := range s.clients {
			close(cl.send)
		}
		s.clients = make(map[*client]struct{})
	})
}

func (s *Session) closeEndedPTYLocked() {
	if s.ptmx == nil {
		s.stopEmitTimerLocked()
		return
	}
	s.flushPendingEmitLocked()
	closePTY(s.ptmx)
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
	return len(s.clients) == 0 && ready()
}

func reap(cmd *exec.Cmd) int {
	if cmd == nil {
		return -1
	}
	err := cmd.Wait()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}
