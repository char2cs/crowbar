package agent_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type recordedOwners struct {
	fakeLedgerOwners
	threadID string
}

func (r recordedOwners) RunnerStart(
	_ context.Context,
	runnerID string,
) (
	string,
	runner.RunnerStarted,
	bool,
	error,
) {
	if runnerID != "r9" {
		return "", runner.RunnerStarted{}, false, nil
	}
	return r.threadID, runner.RunnerStarted{Provider: claude, TerminalSession: "s9"}, true, nil
}

func TestRunnerLookup_ResolvesLiveRunnersAndRecordedStarts(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}))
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
			lookup := agent.NewRunnerLookup(w.agent, recordedOwners{threadID: tc.threadID})

			got, found, err := lookup.RecordedRunner(t.Context(), tc.runnerID)

			require.NoError(t, err)
			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got)
		})
	}
	live, ok := agent.NewRunnerLookup(w.agent, fakeLedgerOwners{}).RunnerByID("r1")
	assert.True(t, ok)
	assert.Equal(t, "t1", live.CurrentChatID)
}
