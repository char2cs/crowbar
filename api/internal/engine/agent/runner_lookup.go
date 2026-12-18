package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type runnerLookup struct {
	live    *lifecycle.RunnerLive
	owners  port.LedgerOwners
	threads threadLookup
}

func (r runnerLookup) RunnerByID(
	runnerID string,
) (
	session.Runner,
	bool,
) {
	return r.live.ByRunner(runnerID)
}

func (r runnerLookup) RecordedRunner(
	ctx context.Context,
	runnerID string,
) (
	runner session.Runner,
	ok bool,
	err error,
) {
	threadID, started, ok, err := r.owners.RunnerStart(ctx, runnerID)
	if err != nil || !ok {
		return session.Runner{}, false, err
	}
	present, err := r.threads.Present(ctx, threadID)
	if err != nil {
		return session.Runner{}, false, fmt.Errorf("agent: recorded runner %s: %w", runnerID, err)
	}
	if !present {
		return session.Runner{}, false, nil
	}
	return session.Runner{
		ID:              runnerID,
		ProviderID:      started.Provider,
		CurrentChatID:   threadID,
		TerminalSession: started.TerminalSession,
	}, true, nil
}
