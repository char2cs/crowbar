package finish

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Finish interface {
	Owed(
		ctx context.Context,
		threadID string,
	) bool
	Owes(
		ctx context.Context,
		threadID string,
		st ledger.State,
	) bool
	Await(
		ctx context.Context,
		threadID string,
	) error
}
