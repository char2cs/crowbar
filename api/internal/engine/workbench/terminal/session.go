package terminal

import (
	"context"
	"fmt"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/wire"
)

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
) []domainterminal.FolderSession {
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
	state domainterminal.ScreenState,
	err error,
) {
	s := e.reg.LiveSession(sessionID)
	if s == nil {
		return domainterminal.ScreenState{}, fmt.Errorf("terminal: screen state: %w: %s", ErrSessionNotFound, sessionID)
	}
	read, ok := s.ScreenState()
	if !ok {
		return domainterminal.ScreenState{}, fmt.Errorf("terminal: screen state: %w: %s", ErrScreenStateUnavailable, sessionID)
	}
	return read, nil
}

func (e *Engine) AwaitScreen(
	ctx context.Context,
	sessionID string,
	ready func(domainterminal.ScreenState) bool,
) error {
	s := e.reg.LiveSession(sessionID)
	if s == nil {
		return fmt.Errorf("terminal: await screen: %w: %s", ErrSessionNotFound, sessionID)
	}
	if err := s.AwaitScreen(ctx, ready); err != nil {
		return fmt.Errorf("terminal: await screen: %w", err)
	}
	return nil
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
	reader wire.Reader,
	writer wire.Writer,
) error {
	return e.stream.Attach(ctx, sessionID, reader, writer)
}

func (e *Engine) Create(
	ctx context.Context,
	owner domainterminal.Owner,
	cwd string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	return e.birth.Create(ctx, owner, cwd, profileID)
}

func (e *Engine) CreateCommand(
	ctx context.Context,
	owner domainterminal.Owner,
	cwd string,
	argv []string,
	env []string,
	onExit func(code int, screen string),
) (
	sessionID string,
	err error,
) {
	return e.birth.CreateCommand(ctx, owner, cwd, argv, env, onExit)
}

func (e *Engine) RestorePersisted(
	ctx context.Context,
	absent func(context.Context, domainterminal.Owner) bool,
) error {
	return e.birth.RestorePersisted(ctx, absent)
}

func (e *Engine) Kill(
	ctx context.Context,
	sessionID string,
) error {
	return e.life.Kill(ctx, sessionID)
}

func (e *Engine) TerminateGraceful(
	ctx context.Context,
	sessionID string,
) error {
	return e.life.TerminateGraceful(ctx, sessionID)
}

func (e *Engine) Suspend(
	ctx context.Context,
	sessionID string,
) error {
	e.life.Suspend(ctx, sessionID)
	return nil
}

func (e *Engine) Shutdown(
	ctx context.Context,
) {
	e.maint.Stop()
	e.life.Shutdown(ctx)
}
