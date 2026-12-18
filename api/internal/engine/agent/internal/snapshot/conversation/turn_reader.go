package conversation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type TurnReader interface {
	Turns(
		ctx context.Context,
		threadID string,
	) (
		[]model.LedgerTurn,
		error,
	)
}
