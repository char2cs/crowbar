package carrier

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func spawnFailure(
	ctx context.Context,
	err error,
) error {
	switch {
	case errors.Is(err, port.ErrTerminalCommandNotFound):
		return fmt.Errorf("prompt: send: replacement spawn: %w", err)
	case errors.Is(err, submission.ErrSpawnRefused):
		return submission.ErrSessionLost
	}
	return submission.Uncertain(ctx, "replacement spawn", err)
}
