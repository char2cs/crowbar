package chatlog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type ReadTurns interface {
	Turns(
		ctx context.Context,
		threadID string,
	) (
		[]chat.LedgerTurn,
		error,
	)
}
