package fault

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

const (
	exitPath = "/testhooks/exit"
	restPath = "/testhooks/rest"
	factKey  = "fact"
)

var ErrNotKilled = errors.New("extkit: engine was not killed at the fact")

func arm(
	ctx context.Context,
	s *session.Session,
	fact string,
) error {
	request := map[string]string{factKey: fact}
	if err := s.Client().Call(ctx, http.MethodPost, exitPath, request, nil); err != nil {
		return fmt.Errorf("crash at %s: arm: %w", fact, err)
	}
	return nil
}

func settle(
	ctx context.Context,
	s *session.Session,
) error {
	if err := s.Client().Call(ctx, http.MethodGet, restPath, nil, nil); err != nil {
		return fmt.Errorf("settle: %w", err)
	}
	return nil
}

func bootAfterKill(
	ctx context.Context,
	s *session.Session,
	fact string,
	triggerErr error,
) error {
	if err := awaitKill(ctx, s, fact, triggerErr); err != nil {
		return err
	}
	s.Client().Close()
	if err := s.Boot(ctx); err != nil {
		return fmt.Errorf("crash at %s: restart: %w", fact, err)
	}
	return nil
}

func disarm(
	ctx context.Context,
	s *session.Session,
) error {
	if err := s.Client().Call(ctx, http.MethodDelete, exitPath, nil, nil); err != nil {
		return fmt.Errorf("disarm: %w", err)
	}
	return nil
}

func awaitKill(
	ctx context.Context,
	s *session.Session,
	fact string,
	triggerErr error,
) error {
	select {
	case <-s.Engine().Exited():
	case <-ctx.Done():
		return errors.Join(fmt.Errorf("crash at %s: %w", fact, ErrNotKilled), triggerErr, ctx.Err())
	}
	if code := s.Engine().ExitCode(); code != engine.KillExitCode {
		return errors.Join(fmt.Errorf("crash at %s: exit code %d: %w", fact, code, ErrNotKilled), triggerErr)
	}
	return nil
}

const (
	FactExtensionChanged = "extension.changed"
	factFolderCreated    = "folder.created"
	FactFolderChanged    = "folder.changed"
	FactFolderDeleted    = "folder.deleted"
	factThreadCreated    = "thread.created"
	factThreadMoved      = "thread.moved"
	FactDecorations      = "decorations.changed"
	factOperation        = "operation.changed"
)

func WriteFacts() []string {
	return []string{
		FactExtensionChanged,
		factFolderCreated,
		FactFolderChanged,
		FactFolderDeleted,
		factThreadCreated,
		factThreadMoved,
		FactDecorations,
		factOperation,
	}
}
