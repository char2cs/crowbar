package launch_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const threadID = "t1"

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]ledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

func assigning(
	*mapping.AliasDescriptor,
) (
	string,
	bool,
) {
	return "--session-id", true
}

func notAssigning(
	*mapping.AliasDescriptor,
) (
	string,
	bool,
) {
	return "--session-id", false
}

func newPlanner(
	l *memoryLedger,
	assign func(*mapping.AliasDescriptor) (string, bool),
	pins func(*mapping.AliasDescriptor) bool,
) *launch.Planner {
	return launch.NewPlanner(l, assign, pins)
}

func pinning(*mapping.AliasDescriptor) bool { return true }

func notPinning(*mapping.AliasDescriptor) bool { return false }

func bound(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindSessionBound, "", "", session.Bound{
		Provider: "claude", SessionID: "s-1", Cause: runner.CauseAssigned,
	})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestPlannerPlan_AfterALostSessionLaunchesFreshAndSaysSo(t *testing.T) {
	l := newLedger()
	bound(t, l)
	st, err := l.State(t.Context(), threadID)
	require.NoError(t, err)
	lost, err := runner.Lose(st, "claude", "s-1", "refused", "r1")
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, lost...)
	require.NoError(t, err)

	got, err := newPlanner(l, notAssigning, notPinning).Plan(t.Context(), threadID, &mapping.AliasDescriptor{ID: "claude"})

	require.NoError(t, err)
	assert.True(t, got.AfterLoss)
	assert.Empty(t, got.ResumeID)
}

func TestPlannerPlan_AFirstLaunchAssignsASessionAndPinsTheRelay(t *testing.T) {
	got, err := newPlanner(newLedger(), assigning, pinning).Plan(t.Context(), threadID, &mapping.AliasDescriptor{ID: "claude"})

	require.NoError(t, err)
	require.NotNil(t, got.Assign)
	assert.NotEmpty(t, got.RelayID)
}

func TestPlannerPlan_AFirstLaunchWithNothingToAssignIsPlain(t *testing.T) {
	got, err := newPlanner(newLedger(), notAssigning, notPinning).Plan(t.Context(), threadID, &mapping.AliasDescriptor{ID: "claude"})

	require.NoError(t, err)
	assert.Nil(t, got.Assign)
	assert.Empty(t, got.RelayID)
}
