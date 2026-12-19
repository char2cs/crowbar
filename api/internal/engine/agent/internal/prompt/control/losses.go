package control

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Losses interface {
	LoseAPISession(
		ctx context.Context,
		threadID string,
		live session.Runner,
		sessionID string,
		cause error,
	)
}
