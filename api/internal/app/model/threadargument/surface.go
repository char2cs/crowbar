package threadargument

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func CheckSurface(
	surface string,
) error {
	switch surface {
	case "", agent.SurfaceChat, agent.SurfaceTerminal:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrUnknownSurface, surface)
	}
}
