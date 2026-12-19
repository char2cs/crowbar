package carry

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func spawnFailure(
	ctx context.Context,
	err error,
) error {
	switch {
	case errors.Is(err, port.ErrTerminalCommandNotFound):
		return fmt.Errorf("prompt: send: replacement spawn: %w", err)
	case errors.Is(err, refusal.ErrSpawnRefused):
		return refusal.ErrSessionLost
	}
	return settle.Uncertain(ctx, "replacement spawn", err)
}
