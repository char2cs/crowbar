package lookup

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	runnerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type runnerLookup struct {
	live    table.Table[runnerexit.Exit]
	owners  ledger.Owners
	threads threadport.Presence
}

func NewRunners(
	live table.Table[runnerexit.Exit],
	owners ledger.Owners,
	threads threadport.Presence,
) runnerport.Lookup {
	return runnerLookup{live: live, owners: owners, threads: threads}
}

func (r runnerLookup) RunnerByID(
	runnerID string,
) (
	model.Runner,
	bool,
) {
	return r.live.ByRunner(runnerID)
}

func (r runnerLookup) RecordedRunner(
	ctx context.Context,
	runnerID string,
) (
	runner model.Runner,
	ok bool,
	err error,
) {
	threadID, started, ok, err := r.owners.RunnerStart(ctx, runnerID)
	if err != nil || !ok {
		return model.Runner{}, false, err
	}
	present, err := r.threads.Present(ctx, threadID)
	if err != nil {
		return model.Runner{}, false, fmt.Errorf("agent: recorded runner %s: %w", runnerID, err)
	}
	if !present {
		return model.Runner{}, false, nil
	}
	return model.Runner{
		ID:              runnerID,
		ProviderID:      started.Provider,
		CurrentChatID:   threadID,
		TerminalSession: started.TerminalSession,
	}, true, nil
}
