package ingest_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

func liveRunnerState(
	t *testing.T,
) (
	st modelledger.State,
) {
	t.Helper()
	st = modelledger.State{ChatID: "t1"}
	row, err := modelledger.NewRow(modelledger.KindRunnerStarted, "", "", runner.Started{RunnerID: "r1", Provider: "p1"})
	require.NoError(t, err)
	row.Seq, row.At = 1, time.Unix(1_000, 0).UTC()
	st.Apply(row)
	return st
}

func TestSubagentScope_NamesTheSubagentOfAnEventAndNothingElse(t *testing.T) {
	assert.Empty(t, ingest.SubagentScope(canonical.Event{}))
	assert.Equal(t, "A", ingest.SubagentScope(canonical.Event{Subagent: &subagent.Event{ID: "A"}}))
}

func TestStopStatus_OnlyAnUnfinishedStopIsInterrupted(t *testing.T) {
	for name, tc := range map[string]struct {
		provider string
		want     ledgerturn.Status
	}{
		"no status":     {"", prompt.TurnStatusDone},
		"completed":     {"completed", prompt.TurnStatusDone},
		"anything else": {"cancelled", prompt.TurnStatusInterrupted},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, ingest.StopStatus(tc.provider))
		})
	}
}

func TestStartsOn_IsTrueOnlyForTheLiveRunner(t *testing.T) {
	st := liveRunnerState(t)

	assert.True(t, ingest.StartsOn(st, "r1"))
	assert.False(t, ingest.StartsOn(st, "r2"))
	assert.False(t, ingest.StartsOn(modelledger.State{ChatID: "t1"}, "r1"))
}

func TestTurnFor_AChatWithNoTurnHasNone(t *testing.T) {
	st := liveRunnerState(t)

	id, ok := ingest.TurnFor(st, ingest.Source{RunnerID: "r1"}, "", "")

	assert.False(t, ok)
	assert.Empty(t, id)
	assert.Empty(t, ingest.RunningTurn(st))
}
