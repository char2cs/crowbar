package due

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Drive interface {
	Changed(
		threadID string,
		st ledger.State,
	)
	Later(
		ctx context.Context,
		threadID string,
	)
}
