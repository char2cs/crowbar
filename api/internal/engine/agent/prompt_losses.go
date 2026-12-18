package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type promptLosses struct {
	losses *lifecycle.ResumeLosses
}

func (p promptLosses) LoseAPISession(
	ctx context.Context,
	threadID string,
	live session.Runner,
	sessionID string,
	cause error,
) {
	p.losses.LoseAPI(ctx, threadID, live, sessionID, cause)
}
