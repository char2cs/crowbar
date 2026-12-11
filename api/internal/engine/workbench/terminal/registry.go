package terminal

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

func ownerKey(
	owner Owner,
) string {
	if owner.ThreadID != "" {
		return owner.ThreadID
	}
	return owner.SpaceID
}

func (e *Engine) lookup(
	id string,
) (
	ent *sessionEntry,
	ok bool,
) {
	e.regMu.RLock()
	defer e.regMu.RUnlock()
	ent, ok = e.entries[id]
	return ent, ok
}

func (e *Engine) register(
	ent *sessionEntry,
) {
	e.regMu.Lock()
	defer e.regMu.Unlock()
	key := ownerKey(ent.owner)
	e.entries[ent.id] = ent
	if e.byOwner[key] == nil {
		e.byOwner[key] = make(map[string]*sessionEntry)
	}
	e.byOwner[key][ent.id] = ent
}

func (e *Engine) unregister(
	ent *sessionEntry,
) {
	e.regMu.Lock()
	defer e.regMu.Unlock()
	if e.entries[ent.id] != ent {
		return
	}
	key := ownerKey(ent.owner)
	delete(e.entries, ent.id)
	delete(e.byOwner[key], ent.id)
	if len(e.byOwner[key]) == 0 {
		delete(e.byOwner, key)
	}
}

func (e *Engine) snapshot() []*sessionEntry {
	e.regMu.RLock()
	defer e.regMu.RUnlock()
	return slices.Collect(maps.Values(e.entries))
}

func (e *Engine) ListSessions() []string {
	e.regMu.RLock()
	defer e.regMu.RUnlock()
	return slices.Collect(maps.Keys(e.entries))
}

func (e *Engine) ListSessionsForThread(
	threadID string,
) []string {
	return e.sessionsOf(threadID)
}

func (e *Engine) ListSessionsForSpace(
	spaceID string,
) []string {
	return e.sessionsOf(spaceID)
}

func (e *Engine) KillForThread(
	ctx context.Context,
	threadID string,
) {
	for _, ent := range e.threadEntries(threadID) {
		ent.mu.Lock()
		effects := e.killLocked(ctx, ent)
		ent.mu.Unlock()
		runEffects(effects)
	}
}

func (e *Engine) threadEntries(
	threadID string,
) []*sessionEntry {
	if threadID == "" {
		return nil
	}
	e.regMu.RLock()
	defer e.regMu.RUnlock()
	return slices.DeleteFunc(
		slices.Collect(maps.Values(e.byOwner[threadID])),
		func(ent *sessionEntry) bool { return ent.owner.ThreadID != threadID },
	)
}

func (e *Engine) SessionsOfFolder(
	folderID string,
) (
	sessions []FolderSession,
) {
	if folderID == "" {
		return nil
	}
	for _, ent := range e.snapshot() {
		if ent.owner.FolderID == folderID {
			sessions = append(sessions, FolderSession{ID: ent.id, ThreadID: ent.owner.ThreadID})
		}
	}
	return sessions
}

func (e *Engine) sessionsOf(
	key string,
) []string {
	e.regMu.RLock()
	defer e.regMu.RUnlock()
	return slices.Collect(maps.Keys(e.byOwner[key]))
}

func (ent *sessionEntry) live() *session.Session {
	return ent.sess.Load()
}

func (e *Engine) liveSession(
	id string,
) *session.Session {
	ent, ok := e.lookup(id)
	if !ok {
		return nil
	}
	return ent.live()
}

func (ent *sessionEntry) stateStringLocked() string {
	switch ent.state {
	case stateLive:
		return liveStateName(ent.sess.Load())
	case stateSuspended:
		return "suspended"
	case stateExited, stateRemoved:
		return ""
	}
	return ""
}

func liveStateName(
	s *session.Session,
) string {
	if s.AttachedCount() > 0 {
		return "active"
	}
	return "detached"
}

func (e *Engine) StateOf(
	sessionID string,
) (
	state string,
	ok bool,
) {
	ent, found := e.lookup(sessionID)
	if !found {
		return "", false
	}
	ent.mu.Lock()
	defer ent.mu.Unlock()
	state = ent.stateStringLocked()
	return state, state != ""
}

func (e *Engine) SessionExists(
	_ context.Context,
	sessionID string,
) bool {
	_, ok := e.lookup(sessionID)
	return ok
}

func (e *Engine) SessionLive(
	_ context.Context,
	sessionID string,
) bool {
	s := e.liveSession(sessionID)
	if s == nil {
		return false
	}
	select {
	case <-s.Done():
		return false
	default:
		return true
	}
}

func (e *Engine) Screen(
	sessionID string,
	since uint64,
) (
	text string,
	gen uint64,
	changed bool,
) {
	s := e.liveSession(sessionID)
	if s == nil {
		return "", 0, false
	}
	return s.ScreenText(since)
}

func (e *Engine) ScreenState(
	sessionID string,
) (
	state ScreenState,
	err error,
) {
	s := e.liveSession(sessionID)
	if s == nil {
		return ScreenState{}, fmt.Errorf("terminal: screen state: %w: %s", ErrSessionNotFound, sessionID)
	}
	read, ok := s.ScreenState()
	if !ok {
		return ScreenState{}, fmt.Errorf("terminal: screen state: %w: %s", ErrScreenStateUnavailable, sessionID)
	}
	return ScreenState(read), nil
}

func (e *Engine) Write(
	ctx context.Context,
	sessionID string,
	data []byte,
) error {
	s := e.liveSession(sessionID)
	if s == nil {
		return fmt.Errorf("terminal: write: %w: %s", ErrSessionNotFound, sessionID)
	}
	if err := context.Cause(ctx); err != nil {
		return fmt.Errorf("terminal: write: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Write(data) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("terminal: write: %w", context.Cause(ctx))
	}
}

func (e *Engine) Resize(
	_ context.Context,
	sessionID string,
	cols uint16,
	rows uint16,
) error {
	s := e.liveSession(sessionID)
	if s == nil {
		return fmt.Errorf("terminal: resize: %w: %s", ErrSessionNotFound, sessionID)
	}
	return s.Resize(cols, rows)
}
