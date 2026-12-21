package message

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Prompter interface {
	Send(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
		provider string,
		selection *agent.ChatSelection,
	) (
		agent.PromptSubmission,
		error,
	)
	Retract(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		agent.RetractResult,
		error,
	)
}
