package snapshot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Views interface {
	View(
		ctx context.Context,
		threadID string,
		fn func(ledger.State) error,
	) error
}
