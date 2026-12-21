package settler

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Settler interface {
	OnBoot(
		ctx context.Context,
	) error
	Fail(
		ctx context.Context,
		threadID string,
		requestID string,
		cause error,
	) error
	Orphaned(
		ctx context.Context,
		threadID string,
	) (
		ledger.State,
		error,
	)
}
