package delivery

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Handoffs interface {
	AssembleFresh(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	AssembleResumed(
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
		[]ledger.Turn,
		error,
	)
}
