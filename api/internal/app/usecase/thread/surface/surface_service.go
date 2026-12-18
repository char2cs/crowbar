package surface

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type surfaceService struct {
	surfaces SurfaceSetter
}

func (s *surfaceService) SwitchToTerminal(
	ctx context.Context,
	id string,
) (
	terminalSessionID string,
	err error,
) {
	return s.set(ctx, id, agent.SurfaceTerminal)
}

func (s *surfaceService) SwitchToNative(
	ctx context.Context,
	id string,
) error {
	_, err := s.set(ctx, id, agent.SurfaceChat)
	return err
}

func (s *surfaceService) set(
	ctx context.Context,
	id string,
	surface string,
) (
	terminalSessionID string,
	err error,
) {
	if err = argument.RequireThread(id); err != nil {
		return "", fmt.Errorf("thread: switch surface: %w", err)
	}
	terminalSessionID, err = s.surfaces.SetSurface(ctx, id, surface)
	if err != nil {
		return "", fmt.Errorf("thread: switch %s to %s: %w", id, surface, err)
	}
	return terminalSessionID, nil
}
