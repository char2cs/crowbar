package terminal

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	noExitCode        = -1
	restoreHomeNotice = "\r\n[crowbar] previous directory unavailable; restored in %s\r\n"
)

func runEffects(
	effects []func(),
) {
	for _, run := range effects {
		run()
	}
}

func screenTextOf(
	ent *sessionEntry,
) string {
	s := ent.sess.Load()
	if s == nil {
		return ""
	}
	text, _, _ := s.ScreenText(0)
	return text
}

func (e *Engine) endLocked(
	ent *sessionEntry,
	to sessionState,
	exitCode int,
) (
	effects []func(),
) {
	e.unregister(ent)
	ent.state = to
	if onExit := ent.onExit; onExit != nil {
		screen := screenTextOf(ent)
		effects = append(effects, func() { onExit(exitCode, screen) })
	}
	ent.onExit = nil
	ent.sess.Store(nil)
	ent.blob = nil
	return effects
}

func (e *Engine) restoreLocked(
	ctx context.Context,
	ent *sessionEntry,
) (
	effects []func(),
	err error,
) {
	if err := e.admit(); err != nil {
		return nil, fmt.Errorf("terminal: restore: %w", err)
	}
	cwd, notice := resolveRestoreCWD(ent.cwd)
	s, err := e.respawnShell(ctx, ent, cwd, notice)
	if err != nil {
		e.reaps.abandon()
		return e.endLocked(ent, stateRemoved, noExitCode), fmt.Errorf("terminal: restore: spawn: %w", err)
	}
	ent.state = stateLive
	ent.sess.Store(s)
	ent.cwd = cwd
	ent.blob = nil
	e.startReaper(ent, s)
	e.reaps.settle()
	return nil, nil
}

func (e *Engine) suspendLocked(
	ent *sessionEntry,
) {
	if ent.state != stateLive || ent.command {
		return
	}
	s := ent.sess.Load()
	if !s.IdleSuspendable() {
		return
	}
	blob, _ := s.Snapshot()
	e.parkLocked(ent, s, blob)
}

func (e *Engine) parkLocked(
	ent *sessionEntry,
	s *session.Session,
	blob []byte,
) {
	ent.cwd = s.CWD()
	ent.state = stateSuspended
	ent.sess.Store(nil)
	ent.blob = blob
	s.Kill()
}

func (e *Engine) killLocked(
	ent *sessionEntry,
) []func() {
	switch ent.state {
	case stateLive:
		s := ent.sess.Load()
		s.Kill()
		return e.endLocked(ent, stateExited, s.ExitCode())
	case stateSuspended:
		return e.endLocked(ent, stateRemoved, noExitCode)
	case stateExited, stateRemoved:
		return nil
	}
	return nil
}

func (e *Engine) Kill(
	_ context.Context,
	sessionID string,
) error {
	ent, ok := e.lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: kill: %w: %s", ErrSessionNotFound, sessionID)
	}
	ent.mu.Lock()
	effects := e.killLocked(ent)
	ent.mu.Unlock()
	runEffects(effects)
	return nil
}

func (e *Engine) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	ent, ok := e.lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: terminate: %w: %s", ErrSessionNotFound, sessionID)
	}
	if s := ent.live(); s != nil {
		s.Terminate(terminateGrace)
	}
	ent.mu.Lock()
	effects := e.killLocked(ent)
	ent.mu.Unlock()
	runEffects(effects)
	return nil
}

func (e *Engine) Suspend(
	_ context.Context,
	sessionID string,
) error {
	ent, ok := e.lookup(sessionID)
	if !ok {
		return nil
	}
	ent.mu.Lock()
	e.suspendLocked(ent)
	ent.mu.Unlock()
	return nil
}

func (e *Engine) Shutdown() {
	reaped := e.reaps.drain()
	for _, ent := range e.snapshot() {
		ent.mu.Lock()
		effects := e.shutdownLocked(ent)
		e.unregister(ent)
		ent.mu.Unlock()
		runEffects(effects)
	}
	<-reaped
}

func (e *Engine) shutdownLocked(
	ent *sessionEntry,
) []func() {
	if ent.state != stateLive {
		return nil
	}
	s := ent.sess.Load()
	if ent.command {
		s.Kill()
		return e.endLocked(ent, stateExited, s.ExitCode())
	}
	blob, _ := s.Snapshot()
	e.parkLocked(ent, s, blob)
	return nil
}

func resolveRestoreCWD(
	cwd string,
) (
	resolved string,
	notice []byte,
) {
	if dirExists(cwd) {
		return cwd, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return home, fmt.Appendf(nil, restoreHomeNotice, home)
}

func dirExists(
	path string,
) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
