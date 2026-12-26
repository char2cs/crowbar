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
	Resume(
		ctx context.Context,
	) error
}
