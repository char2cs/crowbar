package message

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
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
	ReleaseQueue(
		ctx context.Context,
		threadID string,
	) error
	Retract(
		ctx context.Context,
		threadID string,
		requestID string,
		takeBack string,
	) (
		agent.RetractResult,
		error,
	)
	Unqueue(
		ctx context.Context,
		threadID string,
		requestID string,
		takeBack string,
	) (
		agent.RetractResult,
		error,
	)
	Outcomes(
		ctx context.Context,
		threadID string,
		requestIDs []string,
	) (
		map[string]prompt.Outcome,
		error,
	)
}
