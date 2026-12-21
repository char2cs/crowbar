package session

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type ResumePromptSettler interface {
	Settle(
		ctx context.Context,
		threadID string,
		decide func(ledger.State) ([]ledger.Row, error),
	)
}
