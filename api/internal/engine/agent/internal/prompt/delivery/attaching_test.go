package delivery_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID = "t1"
	runnerID = "r1"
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

type handoffs struct {
	past      []ledger.Turn
	assembled int
	resuming  bool
	leftAt    time.Time
}

func (h *handoffs) AssembleFresh(
	context.Context,
	string,
) (
	string,
	error,
) {
	h.assembled++
	return "earlier talk", nil
}

func (h *handoffs) AssembleResumed(
	_ context.Context,
	_ string,
	leftAt time.Time,
) (
	string,
	error,
) {
	h.assembled++
	h.resuming, h.leftAt = true, leftAt
	return "earlier talk", nil
}

func (h *handoffs) Turns(
	context.Context,
	string,
) (
	[]ledger.Turn,
	error,
) {
	return h.past, nil
}

func startTurn(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", session.TurnStarted{RunnerID: runnerID, Provider: "claude"})
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func applied(
	t *testing.T,
	l *memoryLedger,
	prepare func(*testing.T, *memoryLedger),
) {
	t.Helper()
	t.Helper()
	if prepare != nil {
		prepare(t, l)
	}
}

func TestHandoffAttach_AssemblesTheConversationForTheNewCarrier(t *testing.T) {
	older, newer := time.Unix(100, 0), time.Unix(200, 0)
	tests := []struct {
		name         string
		planned      modeldelivery.Plan[*mapping.AliasDescriptor]
		prepare      func(*testing.T, *memoryLedger)
		wantAssembly int
		wantResuming bool
		wantLeftAt   time.Time
		wantTalk     string
	}{
		{
			name:         "a fresh session gets the whole conversation",
			planned:      modeldelivery.Plan[*mapping.AliasDescriptor]{Provider: "claude"},
			wantAssembly: 1,
			wantTalk:     "earlier talk",
		},
		{
			name:         "a resumed session gets what it missed since it left",
			planned:      modeldelivery.Plan[*mapping.AliasDescriptor]{Provider: "claude", Resuming: true, Launch: modeldelivery.SessionLaunch{ResumeID: "s-1"}},
			wantAssembly: 1,
			wantResuming: true,
			wantLeftAt:   newer,
			wantTalk:     "earlier talk",
		},
		{
			name: "an outgoing runner that already turned needs no handoff",
			planned: modeldelivery.Plan[*mapping.AliasDescriptor]{
				Provider: "claude",
				Outgoing: model.Runner{ID: runnerID, ProviderID: "claude"},
			},
			prepare: startTurn,
		},
		{
			name: "an outgoing runner of another provider is replaced with a handoff",
			planned: modeldelivery.Plan[*mapping.AliasDescriptor]{
				Provider: "claude",
				Outgoing: model.Runner{ID: runnerID, ProviderID: "codex"},
			},
			prepare:      startTurn,
			wantAssembly: 1,
			wantTalk:     "earlier talk",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLedger()
			past := &handoffs{past: []ledger.Turn{
				{Provider: "claude", SessionID: "s-1", At: older},
				{Provider: "claude", SessionID: "s-1", At: newer},
				{Provider: "claude", SessionID: "other", At: time.Unix(300, 0)},
			}}
			applied(t, l, tc.prepare)

			got, err := delivery.NewHandoff(l, past).Attach(t.Context(), threadID, tc.planned)

			require.NoError(t, err)
			assert.Equal(t, tc.wantTalk, got.Conversation)
			assert.Equal(t, tc.wantAssembly, past.assembled)
			assert.Equal(t, tc.wantResuming, past.resuming)
			assert.Equal(t, tc.wantLeftAt, past.leftAt)
		})
	}
}
