package lookup_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type recordedOwners struct {
	ledger.Owners
	threadID string
}

func (r recordedOwners) RunnerStart(
	_ context.Context,
	runnerID string,
) (
	string,
	runner.Started,
	bool,
	error,
) {
	if runnerID != "r9" {
		return "", runner.Started{}, false, nil
	}
	return r.threadID, runner.Started{Provider: claude, TerminalSession: "s9"}, true, nil
}

type presentThreads string

func (p presentThreads) Present(
	_ context.Context,
	threadID string,
) (
	bool,
	error,
) {
	return threadID == string(p), nil
}

func TestRunnerLookup_ResolvesLiveRunnersAndRecordedStarts(t *testing.T) {
	live := table.NewTable[runnerexit.Exit]()
	require.NoError(t, live.Add(model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))
	tests := []struct {
		name     string
		runnerID string
		threadID string
		want     model.Runner
		found    bool
	}{
		{"a started runner of a present thread", "r9", "t1", model.Runner{ID: "r9", ProviderID: claude, CurrentChatID: "t1", TerminalSession: "s9"}, true},
		{"a started runner of a deleted thread", "r9", "gone", model.Runner{}, false},
		{"a runner never started", "r0", "t1", model.Runner{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runners := lookup.NewRunners(live, recordedOwners{threadID: tc.threadID}, presentThreads("t1"))

			got, found, err := runners.RecordedRunner(t.Context(), tc.runnerID)

			require.NoError(t, err)
			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got)
		})
	}
	got, ok := lookup.NewRunners(live, recordedOwners{}, presentThreads("t1")).RunnerByID("r1")
	assert.True(t, ok)
	assert.Equal(t, "t1", got.CurrentChatID)
}
