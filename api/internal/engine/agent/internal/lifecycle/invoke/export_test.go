package invoke

import (
	"context"
	"errors"
	"sync"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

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

func StoreWith(
	t *testing.T,
	rows []ledger.Row,
) *FakeLedger {
	t.Helper()
	store := NewFakeLedger()
	if len(rows) == 0 {
		return store
	}
	_, _, err := store.Append(context.Background(), "t1", rows...)
	require.NoError(t, err)
	return store
}

func NewFakeLedger() *FakeLedger {
	return &FakeLedger{states: map[string]ledger.State{}}
}

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runlive.RunnerExit] {
	t.Helper()
	live := table.NewTable[runlive.RunnerExit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
}

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}

type FakePrompts struct {
	Err       error
	Texts     []string
	RequestID []string
}

func (p *FakePrompts) Submit(
	_ context.Context,
	_ string,
	text string,
	requestID string,
) error {
	p.Texts = append(p.Texts, text)
	p.RequestID = append(p.RequestID, requestID)
	return p.Err
}

type FakeCalls struct {
	Wire    string
	Payload map[string]string
	Ok      bool
	Kinds   []string
	Values  []map[string]string
}

func (c *FakeCalls) OutboundCall(
	_ *spawn.AliasDescriptor,
	kind string,
	values map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	c.Kinds = append(c.Kinds, kind)
	c.Values = append(c.Values, values)
	return c.Wire, c.Payload, c.Ok
}

func NewCapabilities(
	surface string,
	d *spawn.AliasDescriptor,
) capability.CapabilitiesContext {
	return capability.NewCapabilitiesContext(
		CapabilityRecords(surface), FakeCapabilityProvider{Id: "codex"}.LastActive, FakeCapabilityDescriptors{D: d},
	)
}

func CapabilityRecords(
	surface string,
) *FakeRecords {
	return &FakeRecords{Records: map[string]record.Record{
		"t1": {ID: "t1", ProviderID: "codex", Surface: surface},
	}}
}

type FakeRecords struct {
	mu      sync.Mutex
	Records map[string]modelrecord.Record
	Applied []asynxModels.Command[modelrecord.Record]
	Err     error
}

func (r *FakeRecords) Get(
	_ context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.Records[id]
	if !ok {
		return modelrecord.Record{}, errors.New("no such thread")
	}
	return record, nil
}

func (r *FakeRecords) Apply(
	_ context.Context,
	command asynxModels.Command[modelrecord.Record],
) (
	modelrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Applied = append(r.Applied, command)
	return modelrecord.Record{}, r.Err
}

type FakeCapabilityDescriptors struct {
	D   *spawn.AliasDescriptor
	Err error
}

func (d FakeCapabilityDescriptors) Get(
	_ context.Context,
	_ string,
) (
	*spawn.AliasDescriptor,
	error,
) {
	return d.D, d.Err
}

type FakeCapabilityProvider struct {
	Id  string
	Err error
}

func (p FakeCapabilityProvider) LastActive(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return p.Id, p.Err
}

func RequireFailure(
	t *testing.T,
	err error,
	text string,
) {
	t.Helper()
	if text == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, text)
}
