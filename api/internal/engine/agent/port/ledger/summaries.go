package ledger

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Summaries interface {
	Summary(
		ctx context.Context,
		chatID string,
	) (
		ledger.Summary,
		error,
	)
	Summaries(
		ctx context.Context,
		chatIDs []string,
	) (
		map[string]ledger.Summary,
		error,
	)
}
