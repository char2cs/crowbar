package failure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func NewSpawnHarness(
	t *testing.T,
) (
	h *spawnHarness,
) {
	t.Helper()
	h = &spawnHarness{
		cwd: t.TempDir(), Store: NewFakeLedger(), Terminal: &FakeTerminal{},
		Exits: &FakeExits{}, Conns: NewConns(), Live: table.NewTable[runnerexit.Exit](),
	}
	h.Records = &FakeRecords{Records: map[string]modelrecord.Record{
		"t1": {ID: "t1", SpaceID: "sp", Cwd: h.cwd, ProviderID: "codex", Model: "gpt", PermissionLevel: "ask"},
	}}
	h.Wire(t)
	return h
}

type spawnHarness struct {
	cwd     string
	Store   *FakeLedger
	Records *FakeRecords

	Terminal *FakeTerminal

	Exits *FakeExits
	Conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Live  table.Table[runnerexit.Exit]

	Failure Failure
}

func (h *spawnHarness) Wire(
	t *testing.T,
) {
	t.Helper()
	losses := resume.NewLosses(h.Store, h.Live, h.Conns)
	_, _, closing := process.NewEnding(h.Terminal, binding.NewAttached[*spawn.AliasDescriptor](), h.Conns, h.Live, h.Exits)
	h.Failure = NewFailure(h.Store, h.Live, closing.ClaimEnd, losses, FakeSnapshots{})
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

type FakeExits struct {
	Reconciled []string
	Unheld     []string
	Reason     string
	OnUnheld   func(runnerID string)
}

func (e *FakeExits) Reconcile(
	_ context.Context,
	runnerID string,
) string {
	e.Reconciled = append(e.Reconciled, runnerID)
	return e.Reason
}

func (e *FakeExits) EndUnheld(
	_ context.Context,
	runnerID string,
) {
	e.Unheld = append(e.Unheld, runnerID)
	if e.OnUnheld != nil {
		e.OnUnheld(runnerID)
	}
}

func (e *FakeExits) OnExit(
	_ string,
	_ string,
	_ string,
	_ runnerexit.ResumeWatch,
) (
	onExit func(int, string),
) {
	return func(
		_ int,
		_ string,
	) {
	}
}

type FakeTerminal struct {
	mu        sync.Mutex
	Terminate []string
	Err       error
	OnExit    func(sessionID string)
	Created   []string
	CreateErr error
}

func (f *FakeTerminal) CreateCommand(
	_ context.Context,
	owner domainterminal.Owner,
	_ string,
	argv []string,
	_ []string,
	_ func(int, string),
) (
	string,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Created = append(f.Created, fmt.Sprint(owner.SpaceID, argv))
	return "term-1", f.CreateErr
}

func (f *FakeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	f.mu.Lock()
	f.Terminate = append(f.Terminate, sessionID)
	err, onExit := f.Err, f.OnExit
	f.mu.Unlock()
	if err == nil && onExit != nil {
		onExit(sessionID)
	}
	return err
}

func (f *FakeTerminal) Write(
	_ context.Context,
	_ string,
	_ []byte,
) error {
	return nil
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

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}

func NewFakeLedger() *FakeLedger {
	return &FakeLedger{states: map[string]ledger.State{}}
}

func (l *FakeLedger) ExitDetail(
	t *testing.T,
) string {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, row := range l.Rows {
		if row.Kind != ledger.KindRunnerExited {
			continue
		}
		var exited runner.Exited
		require.NoError(t, json.Unmarshal(row.Body, &exited))
		return exited.Detail
	}
	return ""
}
