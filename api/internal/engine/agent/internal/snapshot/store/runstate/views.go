package runstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Views interface {
	View(
		ctx context.Context,
		threadID string,
		fn func(ledger.State) error,
	) error
}
