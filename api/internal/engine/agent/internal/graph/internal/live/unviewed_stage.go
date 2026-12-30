package live

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

func NewUnviewedEnd(
	history ledgerport.Ledger,
	running Live,
	ender unviewed.RunnerEnder,
	finished func(
		ctx context.Context,
		threadID string,
	) error,
	records interface {
		Get(ctx context.Context, id string) (record.Record, error)
	},
	judge quiet.Judge,
) unviewed.Unviewing {
	return unviewed.NewUnviewing(
		history,
		running.Locks,
		running.Table,
		ender,
		running.Background,
		unviewed.NewViewedState(),
		finished,
		func(
			ctx context.Context,
			threadID string,
		) bool {
			found, err := records.Get(ctx, threadID)
			if err != nil || found.CreatedBy == "" {
				return false
			}
			verdict, err := judge.Of(ctx, threadID)
			return err == nil && verdict.State == background.StateQuiet
		},
	)
}
