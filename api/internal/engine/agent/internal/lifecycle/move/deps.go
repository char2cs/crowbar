package move

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Holds    lease.Holds
	Store    ledger.Ledger
	Live     table.Table[runnerexit.Exit]
	Quit     func(ctx context.Context, runner model.Runner, cause string) error
	Prepares func(move modelrunner.Move) string
	EmitDue  func(ctx context.Context, threadID string, move modelrunner.Move, prepare string) error
	Applier  Applier
	Touch    progress.Snapshots
}
