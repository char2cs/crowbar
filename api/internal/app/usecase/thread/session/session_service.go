package session

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
)

type sessionService struct {
	resumer Resumer
}

func (s *sessionService) Resume(
	ctx context.Context,
	id string,
) (
	runnerID string,
	err error,
) {
	if err = argument.RequireThread(id); err != nil {
		return "", fmt.Errorf("thread: resume: %w", err)
	}
	runnerID, err = s.resumer.Resume(ctx, id)
	if err != nil {
		return "", fmt.Errorf("thread: resume %s: %w", id, err)
	}
	return runnerID, nil
}

func (s *sessionService) Switch(
	ctx context.Context,
	req SwitchRequest,
) (
	runnerID string,
	err error,
) {
	if err = argument.RequireThread(req.Thread); err != nil {
		return "", fmt.Errorf("thread: switch: %w", err)
	}
	if err = argument.CheckSurface(req.Surface); err != nil {
		return "", fmt.Errorf("thread: switch: %w", err)
	}
	runnerID, err = s.resumer.Switch(ctx, req.Thread, req.Provider, req.Surface)
	if err != nil {
		return "", fmt.Errorf("thread: switch %s: %w", req.Thread, err)
	}
	return runnerID, nil
}

func (s *sessionService) Compact(
	ctx context.Context,
	id string,
) error {
	if err := argument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: compact: %w", err)
	}
	if err := s.resumer.Compact(ctx, id); err != nil {
		return fmt.Errorf("thread: compact %s: %w", id, err)
	}
	return nil
}
