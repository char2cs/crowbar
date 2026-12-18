package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type fakeLedger struct {
	mu     sync.Mutex
	states map[string]transcript.AliasLedgerState
	rows   []transcript.AliasLedgerRow
	seq    int64
}

func newFakeLedger() *fakeLedger {
	return &fakeLedger{states: map[string]transcript.AliasLedgerState{}}
}

func (l *fakeLedger) Do(
	_ context.Context,
	id string,
	decide func(transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error),
) (
	[]transcript.AliasLedgerRow,
	transcript.AliasLedgerState,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, transcript.AliasLedgerState{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *fakeLedger) Append(
	_ context.Context,
	id string,
	rows ...transcript.AliasLedgerRow,
) (
	[]transcript.AliasLedgerRow,
	transcript.AliasLedgerState,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *fakeLedger) State(
	_ context.Context,
	id string,
) (
	transcript.AliasLedgerState,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *fakeLedger) appendLocked(
	id string,
	rows []transcript.AliasLedgerRow,
) transcript.AliasLedgerState {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
		l.rows = append(l.rows, row)
	}
	l.states[id] = state
	return state
}

func (l *fakeLedger) kinds() (
	kinds []transcript.AliasLedgerKind,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, row := range l.rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

type fakeRecords struct {
	mu      sync.Mutex
	records map[string]threadrecord.Record
	applied []asynxModels.Command[threadrecord.Record]
	err     error
}

func (r *fakeRecords) Get(
	_ context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.records[id]
	if !ok {
		return threadrecord.Record{}, errors.New("no such thread")
	}
	return record, nil
}

func (r *fakeRecords) Apply(
	_ context.Context,
	command asynxModels.Command[threadrecord.Record],
) (
	threadrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.applied = append(r.applied, command)
	return threadrecord.Record{}, r.err
}

type fakeProviders struct {
	requireErr error
	mcp        bool
	mcpErr     error
}

func (p fakeProviders) RequireEnabled(
	_ context.Context,
	_ string,
) error {
	return p.requireErr
}

func (p fakeProviders) MCPEnabled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return p.mcp, p.mcpErr
}

type fakeThreadContexts struct {
	text string
	err  error
}

func (c fakeThreadContexts) Context(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return c.text, c.err
}

func TestSpawnChecksRun(t *testing.T) {
	record := threadrecord.Record{
		ID: "t1", ProviderID: "claude", Model: "m", Effort: "e", PermissionLevel: "ask",
	}
	tests := []struct {
		name      string
		providers fakeProviders
		contexts  fakeThreadContexts
		staged    *selection.Selection
		wantErr   bool
		wantModel string
		wantMCP   bool
	}{
		{name: "records selection", providers: fakeProviders{mcp: true}, wantModel: "m", wantMCP: true},
		{name: "staged pick wins", staged: &selection.Selection{Model: "x", Effort: "y"}, wantModel: "x"},
		{name: "disabled provider", providers: fakeProviders{requireErr: errors.New("off")}, wantErr: true},
		{name: "mcp lookup fails", providers: fakeProviders{mcpErr: errors.New("x")}, wantErr: true},
		{name: "context fails", contexts: fakeThreadContexts{err: errors.New("x")}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &fakeRecords{records: map[string]threadrecord.Record{"t1": record}}
			checks := lifecycle.NewSpawnChecks(tc.providers, tc.contexts, records, newFakeLedger())
			pre, err := checks.Run(context.Background(), "t1", "claude", tc.staged)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantModel, pre.Selection.Model)
			require.Equal(t, tc.wantMCP, pre.MCPOn)
		})
	}
}

func TestSpawnChecksRunUnknownThread(t *testing.T) {
	records := &fakeRecords{records: map[string]threadrecord.Record{}}
	checks := lifecycle.NewSpawnChecks(fakeProviders{}, fakeThreadContexts{}, records, newFakeLedger())
	_, err := checks.Run(context.Background(), "gone", "claude", nil)
	require.Error(t, err)
}
