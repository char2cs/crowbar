package lifecycle

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const NoExitCode = -1

type Lifecycle struct {
	reg   *registry.Registry
	store *persist.Persister
	reaps *reap.Tracker
	clock func() time.Time
}

func New(
	reg *registry.Registry,
	store *persist.Persister,
	reaps *reap.Tracker,
	clock func() time.Time,
) *Lifecycle {
	return &Lifecycle{reg: reg, store: store, reaps: reaps, clock: clock}
}

func Run(
	effects []func(),
) {
	for _, run := range effects {
		run()
	}
}

func screenTextOf(
	ent *entry.Entry,
) string {
	s := ent.Live()
	if s == nil {
		return ""
	}
	text, _, _ := s.ScreenText(0)
	return text
}

func (l *Lifecycle) End(
	ctx context.Context,
	ent *entry.Entry,
	to entry.State,
	exitCode int,
) (
	effects []func(),
) {
	l.reg.Unregister(ent)
	if !ent.Command {
		l.store.Discard(ctx, ent)
	}
	ent.State = to
	if onExit := ent.OnExit; onExit != nil {
		screen := screenTextOf(ent)
		effects = append(effects, func() { onExit(exitCode, screen) })
	}
	ent.OnExit = nil
	ent.Sess.Store(nil)
	ent.Blob = nil
	return effects
}

const terminateGrace = 3 * time.Second

func (l *Lifecycle) KillLocked(
	ctx context.Context,
	ent *entry.Entry,
) []func() {
	switch ent.State {
	case entry.Live:
		s := ent.Live()
		s.Kill()
		return l.End(ctx, ent, entry.Exited, s.ExitCode())
	case entry.Suspended:
		return l.End(ctx, ent, entry.Removed, NoExitCode)
	case entry.Exited, entry.Removed:
		return nil
	}
	return nil
}

func (l *Lifecycle) kill(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.Mu.Lock()
	effects := l.KillLocked(ctx, ent)
	ent.Mu.Unlock()
	Run(effects)
}

func (l *Lifecycle) Kill(
	ctx context.Context,
	sessionID string,
) error {
	ent, ok := l.reg.Lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: kill: %w: %s", domainterminal.ErrSessionNotFound, sessionID)
	}
	l.kill(ctx, ent)
	return nil
}

func (l *Lifecycle) TerminateGraceful(
	ctx context.Context,
	sessionID string,
) error {
	ent, ok := l.reg.Lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: terminate: %w: %s", domainterminal.ErrSessionNotFound, sessionID)
	}
	if s := ent.Live(); s != nil {
		s.Terminate(terminateGrace)
	}
	l.kill(ctx, ent)
	return nil
}

func (l *Lifecycle) KillThread(
	ctx context.Context,
	threadID string,
) {
	for _, ent := range l.reg.ThreadEntries(threadID) {
		l.kill(ctx, ent)
	}
}

func (l *Lifecycle) Evict(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.Mu.Lock()
	var effects []func()
	if ent.State == entry.Suspended {
		effects = l.End(ctx, ent, entry.Removed, NoExitCode)
	}
	ent.Mu.Unlock()
	Run(effects)
}

const forcedNotice = "\r\n[crowbar] session suspended to free resources; re-open to restore\r\n"

func (l *Lifecycle) Suspend(
	ctx context.Context,
	sessionID string,
) {
	ent, ok := l.reg.Lookup(sessionID)
	if !ok {
		return
	}
	l.SuspendEntry(ctx, ent, Idle)
}

func (l *Lifecycle) SuspendEntry(
	ctx context.Context,
	ent *entry.Entry,
	mode Mode,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	l.suspendLocked(ctx, ent, mode)
}

func (l *Lifecycle) suspendLocked(
	ctx context.Context,
	ent *entry.Entry,
	mode Mode,
) {
	if ent.State != entry.Live || ent.Command {
		return
	}
	s := ent.Live()
	if !suspendable(s, mode) {
		return
	}
	blob := suspendBlob(s, mode)
	if err := l.store.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: suspend: keeping session live, screen not persisted", "session", ent.ID, "err", err)
		return
	}
	l.Park(ctx, ent, s, blob)
}

func suspendable(
	s *session.Session,
	mode Mode,
) bool {
	if mode == Forced {
		return s.ForceSuspendable()
	}
	return s.IdleSuspendable()
}

func suspendBlob(
	s *session.Session,
	mode Mode,
) []byte {
	if mode == Forced && !s.IsIdle() {
		return s.ForceSuspendSnapshot([]byte(forcedNotice))
	}
	blob, _ := s.Snapshot()
	return blob
}

func (l *Lifecycle) Park(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
	blob []byte,
) {
	ent.CWD = s.CWD()
	ent.LastActive = l.clock()
	l.store.SaveMeta(ctx, ent, persist.RowSuspended)
	ent.State = entry.Suspended
	ent.Sess.Store(nil)
	ent.Blob = blob
	s.Kill()
}

func (l *Lifecycle) Shutdown(
	ctx context.Context,
) {
	reaped := l.reaps.Drain()
	ctx = context.WithoutCancel(ctx)
	for _, ent := range l.reg.Snapshot() {
		ent.Mu.Lock()
		effects := l.shutdownLocked(ctx, ent)
		l.reg.Unregister(ent)
		ent.Mu.Unlock()
		Run(effects)
	}
	<-reaped
}

func (l *Lifecycle) shutdownLocked(
	ctx context.Context,
	ent *entry.Entry,
) []func() {
	if ent.State != entry.Live {
		return nil
	}
	s := ent.Live()
	if ent.Command {
		s.Kill()
		return l.End(ctx, ent, entry.Exited, s.ExitCode())
	}
	blob, _ := s.Snapshot()
	if err := l.store.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: shutdown: screen not persisted", "session", ent.ID, "err", err)
	}
	l.Park(ctx, ent, s, blob)
	return nil
}

func (l *Lifecycle) Watch(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
) {
	go l.reap(context.WithoutCancel(ctx), ent, s)
}

func (l *Lifecycle) reap(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
) {
	defer l.reaps.Done()
	defer safego.Recover("terminal.reap")
	<-s.Done()
	ent.Mu.Lock()
	var effects []func()
	if ent.State == entry.Live && ent.Live() == s {
		effects = l.End(ctx, ent, entry.Exited, s.ExitCode())
	}
	ent.Mu.Unlock()
	Run(effects)
}
