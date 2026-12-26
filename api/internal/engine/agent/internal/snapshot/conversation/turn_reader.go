package conversation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type TurnReader interface {
	Turns(
		ctx context.Context,
		threadID string,
	) (
		[]ledger.Turn,
		error,
	)
}
