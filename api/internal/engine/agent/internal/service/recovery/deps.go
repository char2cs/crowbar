package recovery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Deps struct {
	Thread interface {
		Recover(ctx context.Context) error
	}
	Reconcile interface {
		Run(ctx context.Context) error
	}
	Moves interface {
		Resume(ctx context.Context) error
	}
	Prompt interface {
		HoldQueueOnBoot(ctx context.Context) error
		SettleOnBoot(ctx context.Context) error
	}
	Records interface {
		List(ctx context.Context) ([]record.Record, error)
	}
	Parked interface {
		Failing(ctx context.Context) ([]string, error)
		Restarted(ctx context.Context, threadID string) error
	}
}
