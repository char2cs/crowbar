package exit

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type FakeRetirer struct {
	Retired []string
}

func (r *FakeRetirer) Retire(
	threadID string,
	runnerID string,
) {
	r.Retired = append(r.Retired, threadID+"/"+runnerID)
}

func (r *FakeRetirer) ForgetTelemetry(
	_ context.Context,
	_ string,
) {
}

func (r *FakeRetirer) ExitRows(
	_ ledger.State,
	_ string,
	_ string,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runlive.RunnerExit] {
	t.Helper()
	live := table.NewTable[runlive.RunnerExit]()
	for _, member := range runners {
		require.NoError(t, live.Add(member))
	}
	return live
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

func NewFakeLedger() *FakeLedger {
	return &FakeLedger{states: map[string]ledger.State{}}
}

type FakeLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	Rows   []ledger.Row
	seq    int64
}

func (l *FakeLedger) Do(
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

func (l *FakeLedger) Append(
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

func (l *FakeLedger) State(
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

func (l *FakeLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
		l.Rows = append(l.Rows, row)
	}
	l.states[id] = state
	return state
}

func (l *FakeLedger) Kinds() (
	kinds []ledger.Kind,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, row := range l.Rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

type FakeInjections struct {
	Recorded map[string][]string
	Forgot   []string
}

func (i *FakeInjections) Record(
	runnerID string,
	documents ...string,
) {
	if i.Recorded == nil {
		i.Recorded = map[string][]string{}
	}
	i.Recorded[runnerID] = append(i.Recorded[runnerID], documents...)
}

func (i *FakeInjections) Forget(
	runnerID string,
) {
	i.Forgot = append(i.Forgot, runnerID)
}

type FakeDirs struct {
	Created []string
	Reaped  []string
	Err     error
}

func (d *FakeDirs) Create(
	dir string,
) error {
	d.Created = append(d.Created, dir)
	return d.Err
}

func (d *FakeDirs) Reap(
	_ context.Context,
	_ string,
	dir string,
) {
	d.Reaped = append(d.Reaped, dir)
}

func StartedRow(
	t *testing.T,
	runnerID string,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindRunnerStarted, "", "", runner.Started{RunnerID: runnerID, Provider: "claude"})
	require.NoError(t, err)
	return row
}

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}
