package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Losses interface {
	LoseRefusedExit(
		ctx context.Context,
		runnerID string,
		exit runnerexit.Exit,
	) string

	LoseRefused(
		ctx context.Context,
		threadID string,
		providerID string,
		sessionID string,
		reason string,
		runnerID string,
	)
	LoseAPI(
		ctx context.Context,
		threadID string,
		runner model.Runner,
		sessionID string,
		cause error,
	)
}
