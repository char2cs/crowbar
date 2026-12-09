package prompt

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Handoffs interface {
	AssembleConversation(
		ctx context.Context,
		threadID string,
		resuming bool,
		leftAt time.Time,
	) (
		string,
		error,
	)
	Turns(
		ctx context.Context,
		threadID string,
	) (
		[]domain.LedgerTurn,
		error,
	)
}
