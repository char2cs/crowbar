package terminal

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	noExitCode          = -1
	restoreHomeNotice   = "\r\n[crowbar] previous directory unavailable; restored in %s\r\n"
	forcedSuspendNotice = "\r\n[crowbar] session suspended to free resources; re-open to restore\r\n"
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
	ctx context.Context,
	ent *sessionEntry,
	to sessionState,
	exitCode int,
) (
	effects []func(),
) {
	e.unregister(ent)
	if !ent.command {
		e.discardPersisted(ctx, ent)
	}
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
		return e.endLocked(ctx, ent, stateRemoved, noExitCode), fmt.Errorf("terminal: restore: spawn: %w", err)
	}
	ent.state = stateLive
	ent.sess.Store(s)
	ent.cwd = cwd
	ent.blob = nil
	e.startReaper(ctx, ent, s)
	e.reaps.settle()
	e.saveMeta(ctx, ent, rowDetached)
	return nil, nil
}

func (e *Engine) suspendLocked(
	ctx context.Context,
	ent *sessionEntry,
	mode suspendMode,
) {
	if ent.state != stateLive || ent.command {
		return
	}
	s := ent.sess.Load()
	if !suspendable(s, mode) {
		return
	}
	blob := suspendBlob(s, mode)
	if err := e.writeBuf(ent, blob); err != nil {
		slog.Warn("terminal: suspend: keeping session live, screen not persisted", "session", ent.id, "err", err)
		return
	}
	e.parkLocked(ctx, ent, s, blob)
}

func suspendable(
	s *session.Session,
	mode suspendMode,
) bool {
	if mode == suspendForced {
		return s.ForceSuspendable()
	}
	return s.IdleSuspendable()
}

func suspendBlob(
	s *session.Session,
	mode suspendMode,
) []byte {
	if mode == suspendForced && !s.IsIdle() {
		return s.ForceSuspendSnapshot([]byte(forcedSuspendNotice))
	}
	blob, _ := s.Snapshot()
	return blob
}

func (e *Engine) parkLocked(
	ctx context.Context,
	ent *sessionEntry,
	s *session.Session,
	blob []byte,
) {
	ent.cwd = s.CWD()
	ent.lastActive = e.clock()
	e.saveMeta(ctx, ent, rowSuspended)
	ent.state = stateSuspended
	ent.sess.Store(nil)
	ent.blob = blob
	s.Kill()
}

func (e *Engine) killLocked(
	ctx context.Context,
	ent *sessionEntry,
) []func() {
	switch ent.state {
	case stateLive:
		s := ent.sess.Load()
		s.Kill()
		return e.endLocked(ctx, ent, stateExited, s.ExitCode())
	case stateSuspended:
		return e.endLocked(ctx, ent, stateRemoved, noExitCode)
	case stateExited, stateRemoved:
		return nil
	}
	return nil
}

func (e *Engine) Kill(
	ctx context.Context,
	sessionID string,
) error {
	ent, ok := e.lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: kill: %w: %s", ErrSessionNotFound, sessionID)
	}
	ent.mu.Lock()
	effects := e.killLocked(ctx, ent)
	ent.mu.Unlock()
	runEffects(effects)
	return nil
}

func (e *Engine) TerminateGraceful(
	ctx context.Context,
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
	effects := e.killLocked(ctx, ent)
	ent.mu.Unlock()
	runEffects(effects)
	return nil
}

func (e *Engine) Suspend(
	ctx context.Context,
	sessionID string,
) error {
	ent, ok := e.lookup(sessionID)
	if !ok {
		return nil
	}
	e.suspendEntry(ctx, ent, suspendIdle)
	return nil
}

func (e *Engine) suspendEntry(
	ctx context.Context,
	ent *sessionEntry,
	mode suspendMode,
) {
	ent.mu.Lock()
	defer ent.mu.Unlock()
	e.suspendLocked(ctx, ent, mode)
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

func (e *Engine) maintain(
	ticks <-chan time.Time,
) {
	defer safego.Recover("terminal.maintain")
	defer close(e.maintDone)
	for {
		select {
		case <-e.stop:
			return
		case <-ticks:
			e.runMaintenanceOnce(context.Background())
		}
	}
}

func (e *Engine) runMaintenanceOnce(
	ctx context.Context,
) {
	for _, ent := range e.snapshot() {
		e.flushOnce(ctx, ent)
	}
	for _, detached := range e.detachedByOwner() {
		e.suspendExcess(ctx, detached)
	}
	e.enforceCeiling(ctx)
}

func (e *Engine) candidates() (
	out []candidate,
) {
	ents := e.snapshot()
	out = make([]candidate, 0, len(ents))
	for _, ent := range ents {
		out = append(out, candidateOf(ent))
	}
	return out
}

func candidateOf(
	ent *sessionEntry,
) (
	c candidate,
) {
	ent.mu.Lock()
	defer ent.mu.Unlock()
	c = candidate{ent: ent, lastActive: ent.lastActive, state: ent.state}
	if ent.state != stateLive || ent.command {
		return c
	}
	s := ent.sess.Load()
	c.detached = s.AttachedCount() == 0
	c.idle = c.detached && s.IsIdle()
	return c
}

func byLastActive(
	a candidate,
	b candidate,
) int {
	return a.lastActive.Compare(b.lastActive)
}

func sortOldestFirst(
	cs []candidate,
) {
	slices.SortStableFunc(cs, byLastActive)
}

func (e *Engine) oldestFirst() (
	cs []candidate,
) {
	cs = e.candidates()
	sortOldestFirst(cs)
	return cs
}

func (e *Engine) detachedByOwner() (
	byOwner map[string][]candidate,
) {
	byOwner = make(map[string][]candidate)
	for _, c := range e.candidates() {
		if c.detached {
			key := ownerKey(c.ent.owner)
			byOwner[key] = append(byOwner[key], c)
		}
	}
	return byOwner
}

func (e *Engine) suspendExcess(
	ctx context.Context,
	detached []candidate,
) {
	excess := max(len(detached)-e.limits.SoftPerOwner, 0)
	idle := slices.DeleteFunc(slices.Clone(detached), func(c candidate) bool { return !c.idle })
	sortOldestFirst(idle)
	for _, c := range idle[:min(excess, len(idle))] {
		e.suspendEntry(ctx, c.ent, suspendIdle)
	}
}

func (e *Engine) underCeiling() bool {
	ents := e.snapshot()
	var bytes int64
	for _, ent := range ents {
		bytes += modelBytesOf(ent)
	}
	return len(ents) <= e.limits.MaxSessions && bytes <= e.limits.MaxModelBytes
}

func modelBytesOf(
	ent *sessionEntry,
) int64 {
	ent.mu.Lock()
	defer ent.mu.Unlock()
	switch ent.state {
	case stateLive:
		return ent.sess.Load().ModelBytes()
	case stateSuspended:
		return int64(len(ent.blob))
	case stateExited, stateRemoved:
		return 0
	}
	return 0
}

func (e *Engine) enforceCeiling(
	ctx context.Context,
) {
	steps := []func(context.Context){
		e.dropCachedBlobs,
		e.suspendIdleDetached,
		e.suspendForcedDetached,
		e.evictSuspended,
	}
	for _, step := range steps {
		if e.underCeiling() {
			return
		}
		step(ctx)
	}
}

func (e *Engine) dropCachedBlobs(
	_ context.Context,
) {
	for _, c := range e.oldestFirst() {
		if e.underCeiling() {
			return
		}
		dropCachedBlob(c.ent)
	}
}

func dropCachedBlob(
	ent *sessionEntry,
) {
	if s := ent.live(); s != nil {
		s.DropCachedBlob()
	}
}

func (e *Engine) suspendIdleDetached(
	ctx context.Context,
) {
	for _, c := range e.oldestFirst() {
		if e.underCeiling() {
			return
		}
		if c.idle {
			e.suspendEntry(ctx, c.ent, suspendIdle)
		}
	}
}

func (e *Engine) suspendForcedDetached(
	ctx context.Context,
) {
	for _, c := range e.oldestFirst() {
		if e.underCeiling() {
			return
		}
		if c.detached {
			e.suspendEntry(ctx, c.ent, suspendForced)
		}
	}
}

func (e *Engine) evictSuspended(
	ctx context.Context,
) {
	for _, c := range e.oldestFirst() {
		if e.underCeiling() {
			return
		}
		if c.state == stateSuspended {
			e.evict(ctx, c.ent)
		}
	}
}

func (e *Engine) evict(
	ctx context.Context,
	ent *sessionEntry,
) {
	ent.mu.Lock()
	var effects []func()
	if ent.state == stateSuspended {
		effects = e.endLocked(ctx, ent, stateRemoved, noExitCode)
	}
	ent.mu.Unlock()
	runEffects(effects)
}
