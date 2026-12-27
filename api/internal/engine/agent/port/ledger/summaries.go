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
}
