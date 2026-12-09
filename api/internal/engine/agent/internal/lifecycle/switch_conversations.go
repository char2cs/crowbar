package lifecycle

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type SwitchConversations interface {
	Whole(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	Since(
		ctx context.Context,
		threadID string,
		leftAt time.Time,
	) (
		string,
		error,
	)
	Turns(
		ctx context.Context,
		threadID string,
	) (
		[]model.LedgerTurn,
		error,
	)
}
