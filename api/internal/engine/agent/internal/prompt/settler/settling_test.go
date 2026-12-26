package settler_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
	runnerID  = "r1"
)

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

type sweep []string

func (s sweep) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return s, nil
}

func (sweep) Release(
	string,
) {
}

func (s sweep) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (s sweep) Forget(
	context.Context,
	string,
) error {
	return nil
}

func pendingOn(
	t *testing.T,
	l *memoryLedger,
	runner string,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: requestID, Text: "hello", Origin: prompt.OriginCrowbar,
		Delivery: prompt.DeliveryRestart, RunnerID: runner,
	})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func newSettler(
	l *memoryLedger,
	launching string,
) settler.Settler {
	return settler.New(settler.Deps{
		Ledger: l,
		Sweep:  sweep{threadID},
		ByThread: func(string) (
			model.Runner,
			bool,
		) {
			return model.Runner{ID: runnerID}, true
		},
		Launching: func(id string) bool { return id == launching },
	})
}

func TestSettlerOrphaned_SettlesPromptsOfRunnersThatAreGone(t *testing.T) {
	tests := []struct {
		name       string
		runner     string
		wantStatus prompt.Status
	}{
		{"live runner keeps it pending", runnerID, prompt.StatusPending},
		{"gone runner settles it", "gone", prompt.StatusSettled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			pendingOn(t, l, tc.runner)

			st, err := newSettler(l, "").Orphaned(t.Context(), threadID)

			require.NoError(t, err)
			got, ok := st.Receipt(requestID)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, got.Status)
		})
	}
}

func TestSettlerOrphaned_SparesARunnerThatIsStillLaunching(t *testing.T) {
	l := newLedger()
	pendingOn(t, l, "booting")

	st, err := newSettler(l, "booting").Orphaned(t.Context(), threadID)

	require.NoError(t, err)
	assert.Len(t, st.PendingPrompts(), 1)
}
