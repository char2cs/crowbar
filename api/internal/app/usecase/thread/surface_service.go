package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type surfaceService struct {
	surfaces SurfaceSetter
}

func (s *surfaceService) SwitchToTerminal(
	ctx context.Context,
	id string,
) error {
	return s.set(ctx, id, agent.SurfaceTerminal)
}

func (s *surfaceService) SwitchToNative(
	ctx context.Context,
	id string,
) error {
	return s.set(ctx, id, agent.SurfaceChat)
}

func (s *surfaceService) set(
	ctx context.Context,
	id string,
	surface string,
) error {
	if err := requireThread(id); err != nil {
		return fmt.Errorf("thread: switch surface: %w", err)
	}
	if err := s.surfaces.SetSurface(ctx, id, surface); err != nil {
		return fmt.Errorf("thread: switch %s to %s: %w", id, surface, err)
	}
	return nil
}
