package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type ResumePromptSettler interface {
	Settle(
		ctx context.Context,
		threadID string,
		decide func(ledger.State) ([]ledger.Row, error),
	)
}
