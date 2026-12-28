package due

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Watch interface {
	Changed(
		threadID string,
		st ledger.State,
	)
	Later(
		ctx context.Context,
		threadID string,
	)
	Resume(
		ctx context.Context,
	) error
}
