package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

const (
	exitPath  = "/testhooks/exit"
	factKey   = "fact"
	disarmKey = "disarm"
)

var ErrNotKilled = errors.New("extkit: engine was not killed at the fact")

func (s *HarnessSession) CrashAt(
	ctx context.Context,
	fact string,
	trigger func(context.Context) error,
) error {
	request := map[string]string{factKey: fact}
	if err := s.client.Call(ctx, http.MethodPost, exitPath, request, nil); err != nil {
		return fmt.Errorf("crash at %s: arm: %w", fact, err)
	}
	triggerErr := trigger(ctx)
	if err := s.awaitKill(ctx, fact, triggerErr); err != nil {
		return err
	}
	s.client.Close()
	if err := s.boot(ctx); err != nil {
		return fmt.Errorf("crash at %s: restart: %w", fact, err)
	}
	return nil
}

func (s *HarnessSession) disarm(
	ctx context.Context,
) error {
	if err := s.client.Call(ctx, http.MethodPost, exitPath, map[string]bool{disarmKey: true}, nil); err != nil {
		return fmt.Errorf("disarm: %w", err)
	}
	return nil
}

func (s *HarnessSession) awaitKill(
	ctx context.Context,
	fact string,
	triggerErr error,
) error {
	select {
	case <-s.engine.Exited():
	case <-ctx.Done():
		return errors.Join(fmt.Errorf("crash at %s: %w", fact, ErrNotKilled), triggerErr, ctx.Err())
	}
	if code := s.engine.ExitCode(); code != KillExitCode {
		return errors.Join(fmt.Errorf("crash at %s: exit code %d: %w", fact, code, ErrNotKilled), triggerErr)
	}
	return nil
}
