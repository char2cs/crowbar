package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Prompts interface {
	Send(
		ctx context.Context,
		req SendRequest,
	) (
		submission agent.PromptSubmission,
		err error,
	)
	Retract(
		ctx context.Context,
		id string,
		requestID string,
	) (
		result agent.RetractResult,
		err error,
	)
}
