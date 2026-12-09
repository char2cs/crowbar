package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Losses interface {
	LoseAPISession(
		ctx context.Context,
		threadID string,
		live model.Runner,
		sessionID string,
		cause error,
	)
}
