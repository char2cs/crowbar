package agent

import (
	"context"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type promptLosses struct {
	losses runnerdep.Losses
}

func (p promptLosses) LoseAPISession(
	ctx context.Context,
	threadID string,
	live model.Runner,
	sessionID string,
	cause error,
) {
	p.losses.LoseAPI(ctx, threadID, live, sessionID, cause)
}
