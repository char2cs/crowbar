package recovery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type views interface {
	View(
		ctx context.Context,
		threadID string,
		fn func(ledger.State) error,
	) error
}
