package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

type promptLosses struct {
	losses resume.Losses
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
