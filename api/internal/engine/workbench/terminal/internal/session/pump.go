package session

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"os"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const (
	foregroundSampleInterval = 250 * time.Millisecond
	pumpReadBufferBytes      = 64 * 1024
	pumpComponentName        = "terminal.session.pump"
)

func (s *Session) pumpStep(chunk []byte) {
	path, ok := parseLastOSC7(chunk)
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
	if isNormalPTYClose(err) {
		return
	}
	slog.Error("terminal: pump error", "component", "terminal", "session", s.id, "err", err)
}

func isNormalPTYClose(
	err error,
) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, os.ErrClosed) {
		return true
	}
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == syscall.EIO
}

func (s *Session) fanOutFrameLocked(
	frame OutputFrame,
) {
	var overflow []*client
	for cl := range s.clients {
		select {
		case cl.send <- frame:
		default:
			overflow = append(overflow, cl)
		}
	}
	for _, cl := range overflow {
		delete(s.clients, cl)
		close(cl.send)
	}
}
