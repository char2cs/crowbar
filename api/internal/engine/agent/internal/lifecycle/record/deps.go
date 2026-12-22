package record

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Store         ledger.Ledger
	Live          table.Table[runnerexit.Exit]
	Records       supplier.Records
	Retirer       runnerdep.TurnRetirer
	Divide        func(ctx context.Context, threadID, kind, detail string)
	Wake          func()
	CommitCarried func(ctx context.Context, threadID, model, effort string) error
	Touch         progress.Snapshots
	Teardown      func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error
	Exits         runnerdep.Exits
}
