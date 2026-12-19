package terminal

import (
	"context"
	"fmt"
)

func (e *Engine) ListSessions() []string {
	return e.reg.IDs()
}

func (e *Engine) ListSessionsForThread(
	threadID string,
) []string {
	return e.reg.IDsOf(threadID)
}

func (e *Engine) ListSessionsForSpace(
	spaceID string,
) []string {
	return e.reg.IDsOf(spaceID)
}

func (e *Engine) SessionsOfFolder(
	folderID string,
) []FolderSession {
	return e.reg.FolderSessions(folderID)
}

func (e *Engine) StateOf(
	sessionID string,
) (
	state string,
	ok bool,
) {
	ent, found := e.reg.Lookup(sessionID)
	if !found {
		return "", false
	}
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	state = ent.StateNameLocked()
	return state, state != ""
}

func (e *Engine) SessionExists(
	_ context.Context,
	sessionID string,
) bool {
	_, ok := e.reg.Lookup(sessionID)
	return ok
}

func (e *Engine) SessionLive(
	_ context.Context,
	sessionID string,
) bool {
	s := e.reg.LiveSession(sessionID)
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
	s := e.reg.LiveSession(sessionID)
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
	s := e.reg.LiveSession(sessionID)
	if s == nil {
		return ScreenState{}, fmt.Errorf("terminal: screen state: %w: %s", ErrSessionNotFound, sessionID)
	}
	read, ok := s.ScreenState()
	if !ok {
		return ScreenState{}, fmt.Errorf("terminal: screen state: %w: %s", ErrScreenStateUnavailable, sessionID)
	}
	return read, nil
}

func (e *Engine) Write(
	ctx context.Context,
	sessionID string,
	data []byte,
) error {
	s := e.reg.LiveSession(sessionID)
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
	s := e.reg.LiveSession(sessionID)
	if s == nil {
		return fmt.Errorf("terminal: resize: %w: %s", ErrSessionNotFound, sessionID)
	}
	return s.Resize(cols, rows)
}

func (e *Engine) Attach(
	ctx context.Context,
	sessionID string,
	reader InputReader,
	writer OutputWriter,
) error {
	return e.stream.Attach(ctx, sessionID, reader, writer)
}
