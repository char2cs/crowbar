package staged_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/staged"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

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

type selections struct {
	row     record.Record
	models  []string
	efforts []string
}

func (s *selections) selector(
	provider *mapping.AliasDescriptor,
	l *memoryLedger,
) staged.Selector {
	return staged.New(staged.Deps{
		Holds:  lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
		Ledger: l,
		Record: func(
			context.Context,
			string,
		) (
			record.Record,
			error,
		) {
			return s.row, nil
		},
		SetSelection: func(
			_ context.Context,
			_,
			model,
			effort string,
		) error {
			s.row.Model, s.row.Effort = model, effort
			return nil
		},
		Target: func(
			context.Context,
			string,
			string,
		) (
			submission.Target[*mapping.AliasDescriptor],
			error,
		) {
			return submission.Target[*mapping.AliasDescriptor]{Descriptor: provider}, nil
		},
		Models: func(*mapping.AliasDescriptor) []string { return s.models },
		Efforts: func(
			*mapping.AliasDescriptor,
			string,
		) []string {
			return s.efforts
		},
		RequireAccepting: func(
			context.Context,
			string,
		) error {
			return nil
		},
	})
}

func newSelections() *selections {
	return &selections{row: record.Record{ID: threadID, ProviderID: "claude"}, models: []string{"m1"}, efforts: []string{"low"}}
}

func turned(
	t *testing.T,
	l *memoryLedger,
) {
	t.Helper()
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", session.TurnStarted{RunnerID: "r1", Provider: "claude"})
	require.NoError(t, err)
	_, state, err := l.Append(t.Context(), threadID, started)
	require.NoError(t, err)
	ended, err := ledgerprompt.EndTurn(state, ledgerprompt.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = l.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)
}

func TestSelectorSet_StoresTheSelectionOfAnUntouchedThread(t *testing.T) {
	chosen := newSelections()
	selecting := chosen.selector(&mapping.AliasDescriptor{ID: "claude"}, newLedger())

	require.NoError(t, selecting.Set(t.Context(), threadID, "m1", "low"))

	assert.Equal(t, "m1", chosen.row.Model)
	assert.Equal(t, "low", chosen.row.Effort)
}
