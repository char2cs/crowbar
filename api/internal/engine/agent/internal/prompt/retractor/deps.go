package retractor

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Record     func(ctx context.Context, threadID string) (record.Record, error)
	Holds      lease.Holds
	Ledger     ledger.Ledger
	View       func(threadID string) (view table.View, ok bool)
	Connected  func(runnerID string) bool
	Interrupt  func(ctx context.Context, runner model.Runner) bool
	MarkEnding func(runner model.Runner, cause string) (retiring bool)
	EndMarked  func(ctx context.Context, runner model.Runner) error
}
