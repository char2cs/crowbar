package spawnrun

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/failure"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/fork"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

func NewSpawnHarness(
	t *testing.T,
) (
	h *spawnHarness,
) {
	t.Helper()
	h = &spawnHarness{
		home: t.TempDir(), cwd: t.TempDir(), Store: NewFakeLedger(), Providers: &FakeProviders{}, Terminal: &FakeTerminal{},
		Dirs: &FakeDirs{}, Exits: &FakeExits{}, Conns: NewConns(), Live: table.NewTable[runnerexit.Exit](),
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
	Live      table.Table[runnerexit.Exit]
	Wake      *fakeWake
	Carried   *fakeCarried
	Injection *FakeInjections
	Prepare   prepare.Prepare
	Assemble  assemble.Assemble
	Launcher  launch.Launch
	Fork      fork.Fork
	Recorder  record.Record
	Failure   failure.Failure
	Runner    Runner

	ApiTransport bool
}

func (h *spawnHarness) Wire(
	t *testing.T,
) {
	t.Helper()
	cfg := environment.Config{Home: h.home, DaemonHost: "127.0.0.1:1", CrowbarBin: "crowbar", NoAPITransport: !h.ApiTransport}
	descriptors := shippedDescriptors{source: descriptor.New(t.TempDir())}
	surfaces := presence.NewSurfaces()
	divide := workdir.NewRunnerDivider(h.Store).Divide
	abandonValue := abandon.NewAbandon(h.Conns, h.Injection, surfaces, h.Dirs).Abandon
	losses := resume.NewLosses(h.Store, h.Live, h.Conns)
	teardown := abandon.NewTeardown(h.Terminal, h.Conns).Teardown
	_, _, closing := process.NewEnding(h.Terminal, binding.NewAttached[*spawn.AliasDescriptor](), h.Conns, h.Live, h.Exits)
	pump := relay.NewPump(FakeHooks{}.Hook, FakeAnswers{}.Await, FailingAgents{}, conn.NewLossHandler(h.Conns).Lost)
	transport := apiserve.NewTransport(
		startup.NewStart(cfg, FakePlan{}, h.Conns, FakeOrigins{}.Origin, h.serveFork()),
		startup.NewSession(h.Conns, losses), pump, FakePlan{}, divide,
	)
	h.Prepare = prepare.NewPrepare(
		prepare.NewChecks(h.Providers, FakeThreadContexts{}, h.Records, h.Store),
		site.NewSite(h.home, h.Dirs, FakePaths{}).Resolve, descriptors, h.Store, fakeSigils{}.Guard,
		fakeAttachments{}.Materialize, abandonValue,
	)
	h.Assemble = assemble.NewAssemble(assemble.Deps{
		Plan:       FakePlan{},
		Render:     render.NewRender(cfg, FakeTokens{}, FakePaths{}, FakeHookURL{}, FakePromptTexts{}).Render,
		BuildPlan:  render.NewPlanner((&FakeInjector{Injection: mcpinject.Injection{}}).Inject, FakeBinPath{}).Build,
		Transport:  transport,
		Injections: h.Injection,
		Live:       h.Live,
		Require:    h.Providers.RequireEnabled,
		Surfaces:   surfaces,
		Divide:     divide,
		Abandon:    abandonValue,
	})
	h.Fork = fork.NewFork(fork.Deps{
		Terminal:  h.Terminal,
		Conns:     h.Conns,
		Live:      h.Live,
		Exits:     h.Exits,
		Abandon:   abandonValue,
		Teardown:  teardown,
		Push:      conn.NewPush(h.Conns).Push,
		WatchConn: conn.NewApiserveWatch(h.Conns).Exit,
		Losses:    losses,
	})
	h.Recorder = record.NewRecord(record.Deps{
		Store:         h.Store,
		Live:          h.Live,
		Records:       h.Records,
		Retirer:       &FakeRetirer{},
		Divide:        divide,
		Wake:          h.Wake.Wake,
		CommitCarried: h.Carried.Commit,
		Touch:         FakeSnapshots{},
		Teardown:      teardown,
		Exits:         h.Exits,
	})
	h.Launcher = launch.NewLaunch(h.Store, FakePlan{}, h.Fork.Run, h.Recorder.Record, abandonValue, h.Injection, failure.BeforeLaunch)
	h.Failure = failure.NewFailure(h.Store, h.Live, closing.ClaimEnd, losses, FakeSnapshots{})
	h.Runner = NewRunner(Deps{
		Holds:       lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
		Phases:      progress.NewPhases(FakeSnapshots{}),
		Records:     h.Records,
		Providers:   h.Providers,
		Descriptors: descriptors,
		Prepare:     h.Prepare.Run,
		Assemble:    h.Assemble.Run,
		Launch:      h.Launcher.Run,
		Failure:     h.Failure.Record,
	})
}

func (h *spawnHarness) serveFork() func(
	argv []string,
) (
	func(),
	protocol.JSONRPCStdio,
	error,
) {
	var bin env.BinPath = FakeBinPath{}
	if h.ApiTransport {
		bin = SelfBinPath{}
	}
	return func(
		argv []string,
	) (
		func(),
		protocol.JSONRPCStdio,
		error,
	) {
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

type fakeAttachments struct{}

func (fakeAttachments) Materialize(
	_ string,
	_ string,
	text string,
) string {
	return text
}

type FakeAnswers struct{}

func (FakeAnswers) Await(
	_ context.Context,
	_ string,
) (
	[]byte,
	error,
) {
	return nil, nil
}

type fakeSigils struct{}

func (fakeSigils) Guard(
	_ []string,
	_ string,
	_ string,
	text string,
) string {
	return text
}

type FakeHooks struct{}

func (FakeHooks) Hook(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ []byte,
) (
	[]byte,
	string,
	error,
) {
	return nil, "", nil
}

type shippedDescriptors struct {
	source descriptor.Registry
}

func (s shippedDescriptors) Get(
	ctx context.Context,
	providerID string,
) (
	*spawn.AliasDescriptor,
	error,
) {
	return s.source.Get(ctx, providerID, nil)
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

type FakePlan struct{}

func (FakePlan) Steps(
	_ *spawn.AliasDescriptor,
	_ modelselection.Selection,
) []spawn.Step {
	return nil
}

func (FakePlan) APISteps(
	_ *spawn.AliasDescriptor,
	_ modelselection.Selection,
) []spawn.Step {
	return nil
}

func (FakePlan) Resolve(
	_ *spawn.AliasDescriptor,
	selection modelselection.Selection,
) modelselection.Selection {
	return selection
}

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

type FakeInjector struct {
	Injection mcpinject.Injection
	Err       error
	Requests  []mcpinject.Request
}

func (i *FakeInjector) Inject(
	_ context.Context,
	req mcpinject.Request,
) (
	mcpinject.Injection,
	error,
) {
	i.Requests = append(i.Requests, req)
	return i.Injection, i.Err
}

type FakePromptTexts struct{}

func (FakePromptTexts) HandoffPointer() string {
	return "pointer"
}

func (FakePromptTexts) CapabilitiesInstruction() string {
	return "capabilities"
}

type FakeHookURL struct{}

func (FakeHookURL) Read(
	home string,
) (
	string,
	error,
) {
	return "http://" + home, nil
}

type FakePaths struct{}

func (FakePaths) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "attachments", threadID)
}

func (FakePaths) RelayDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "relay", threadID)
}

func (FakePaths) RunnerDir(
	home string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return filepath.Join(home, "runners", threadID, runnerID, provider)
}

type FakeTokens struct{}

func (FakeTokens) MintRunner(
	runnerID string,
) string {
	return "run-" + runnerID
}

func (FakeTokens) MintRelay(
	relayID string,
	_ string,
) string {
	return "relay-" + relayID
}

type FakeThreadContexts struct {
	text string
	Err  error
}

func (c FakeThreadContexts) Context(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return c.text, c.Err
}

type FakeOrigins struct{}

func (FakeOrigins) Origin(
	_ string,
	_ string,
	_ string,
) protocol.ApidriverOrigin {
	return nil
}

type FailingAgents struct{}

func (FailingAgents) HookAgent(
	_ context.Context,
	_ model.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{}, errors.New("no agent")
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
	found, ok := r.Records[id]
	if !ok {
		return modelrecord.Record{}, errors.New("no such thread")
	}
	return found, nil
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
