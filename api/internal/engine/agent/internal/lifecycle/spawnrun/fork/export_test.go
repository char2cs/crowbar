package fork

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func NewSpawnHarness(
	t *testing.T,
) (
	h *spawnHarness,
) {
	t.Helper()
	h = &spawnHarness{
		home: t.TempDir(), cwd: t.TempDir(), Store: NewFakeLedger(), Providers: &FakeProviders{}, Terminal: &FakeTerminal{},
		Dirs: &FakeDirs{}, Exits: &FakeExits{}, Conns: NewConns(), Live: table.NewTable[runlive.RunnerExit](),
		Wake: &fakeWake{}, Carried: &fakeCarried{}, Injection: &FakeInjections{},
	}
	h.Records = &FakeRecords{Records: map[string]modelrecord.Record{
		"t1": {ID: "t1", SpaceID: "sp", Cwd: h.cwd, ProviderID: "codex", Model: "gpt", PermissionLevel: "ask"},
	}}
	h.Wire(t)
	return h
}

type fakeCarried struct {
	Committed []string
}

func (c *fakeCarried) Commit(
	_ context.Context,
	threadID string,
	selectedModel string,
	effort string,
) error {
	c.Committed = append(c.Committed, threadID+"/"+selectedModel+"/"+effort)
	return nil
}

type fakeWake struct {
	Woken atomic.Int32
}

func (w *fakeWake) Wake() {
	w.Woken.Add(1)
}

type spawnHarness struct {
	home      string
	cwd       string
	Store     *FakeLedger
	Records   *FakeRecords
	Providers *FakeProviders
	Terminal  *FakeTerminal
	Dirs      *FakeDirs
	Exits     *FakeExits
	Conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Live      table.Table[runlive.RunnerExit]
	Wake      *fakeWake
	Carried   *fakeCarried
	Injection *FakeInjections
	Fork      SpawnFork

	ApiTransport bool
}

func (h *spawnHarness) Wire(
	t *testing.T,
) {
	t.Helper()
	surfaces := presence.NewSurfaces()
	abandonValue := abandon.NewSpawnAbandon(h.Conns, h.Injection, surfaces, h.Dirs).Abandon
	losses := resume.NewLosses(h.Store, h.Live, h.Conns)
	teardown := abandon.NewSpawnTeardown(h.Terminal, h.Conns).Teardown
	h.Fork = NewSpawnFork(
		h.Terminal, h.Conns, h.Live, h.Exits, abandonValue, teardown,
		conn.NewPush(h.Conns).Push, conn.NewApiserveWatch(h.Conns).Exit, losses,
	)
}

func (h *spawnHarness) serveFork() func([]string) (func(), protocol.JSONRPCStdio, error) {
	var bin port.BinPath = FakeBinPath{}
	if h.ApiTransport {
		bin = SelfBinPath{}
	}
	return func(argv []string) (func(), protocol.JSONRPCStdio, error) {
		return apiproc.ForkApiserve(bin, argv)
	}
}

type SelfBinPath struct{}

func (SelfBinPath) Resolve(
	_ string,
) string {
	return os.Args[0]
}

type FakeBinPath struct{}

func (FakeBinPath) Resolve(
	name string,
) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return name
	}
	return path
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
	_ runlive.ResumeWatch,
) (
	onExit func(int, string),
) {
	return func(
		_ int,
		_ string,
	) {
	}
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
	spaceID string,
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
	f.Created = append(f.Created, fmt.Sprint(spaceID, argv))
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

type FakeProviders struct {
	RequireErr error
	Mcp        bool
	McpErr     error
}

func (p FakeProviders) RequireEnabled(
	_ context.Context,
	_ string,
) error {
	return p.RequireErr
}

func (p FakeProviders) MCPEnabled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return p.Mcp, p.McpErr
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

func NewConn(
	t *testing.T,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	return NewConnServing(t, func(*peer.LinePeer) {})
}

func NewConnServing(
	t *testing.T,
	serve func(linePeer *peer.LinePeer),
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	d := ShippedDescriptor(t, "codex")
	in, out, linePeer := peer.StdioPipe(t)
	go func() {
		serveHandshake(linePeer)
		serve(linePeer)
	}()
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	return link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
}

func serveHandshake(
	linePeer *peer.LinePeer,
) {
	var hello struct {
		ID any `json:"id"`
	}
	if linePeer.ReadJSON(&hello) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	_, _ = linePeer.Read()
}

func ShippedDescriptor(
	t *testing.T,
	id string,
) *spawn.AliasDescriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

func NewFailingConn(
	t *testing.T,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	d := ShippedDescriptor(t, "codex")
	in, out, linePeer := peer.StdioPipe(t)
	go func() {
		serveHandshake(linePeer)
		_ = linePeer.Close()
	}()
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	return link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
}
