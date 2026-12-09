package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type ResumePromptSettler interface {
	Settle(
		ctx context.Context,
		threadID string,
		decide func(transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error),
	)
}
