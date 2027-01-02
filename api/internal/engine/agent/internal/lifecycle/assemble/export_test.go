package assemble

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

func NewSpawnHarness(
	t *testing.T,
) (
	h *spawnHarness,
) {
	t.Helper()
	h = &spawnHarness{
		home: t.TempDir(), cwd: t.TempDir(), Store: NewFakeLedger(), Providers: &FakeProviders{},
		Dirs: &FakeDirs{}, Conns: NewConns(), Live: table.NewTable[runnerexit.Exit](),
		Injection: &FakeInjections{}, Inject: (&FakeInjector{}).Inject,
	}
	h.Records = &FakeRecords{Records: map[string]modelrecord.Record{
		"t1": {ID: "t1", SpaceID: "sp", Cwd: h.cwd, ProviderID: "codex", Model: "gpt", PermissionLevel: "ask"},
	}}
	h.Wire(t)
	return h
}

type spawnHarness struct {
	home      string
	cwd       string
	Store     *FakeLedger
	Records   *FakeRecords
	Providers *FakeProviders

	Dirs *FakeDirs

	Conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Live  table.Table[runnerexit.Exit]

	Injection *FakeInjections
	Prepare   prepare.Prepare
	Assemble  Assemble

	ApiTransport bool
	Inject       func(ctx context.Context, req mcpinject.Request) (mcpinject.Injection, error)
	Transport    apiserve.Transport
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
	pump := relay.NewPump(FakeHooks{}.Hook, FailingAgents{}, conn.NewLossHandler(h.Conns).Lost)
	transport := apiserve.NewTransport(
		startup.NewStart(cfg, FakePlan{}, h.Conns, FakeOrigins{}.Origin, h.serveFork()),
		startup.NewSession(h.Conns, losses), pump, FakePlan{}, divide,
	)
	h.Prepare = prepare.NewPrepare(
		prepare.NewChecks(h.Providers, FakeThreadContexts{}, h.Records, h.Store),
		site.NewSite(h.home, h.Dirs, FakePaths{}).Resolve, descriptors, h.Store, fakeSigils{}.Guard,
		fakeAttachments{}.Materialize, abandonValue,
	)
	h.Transport = transport
	h.Assemble = NewAssemble(Deps{
		Plan:       FakePlan{},
		Render:     render.NewRender(cfg, FakeTokens{}, FakePaths{}, FakeHookURL{}, FakePromptTexts{}).Render,
		BuildPlan:  render.NewPlanner(FakeBinPath{}).Build,
		Inject:     h.Inject,
		Transport:  transport,
		Injections: h.Injection,
		Live:       h.Live,
		Require:    h.requireEnabled,
		Surfaces:   surfaces,
		Divide:     divide,
		Abandon:    abandonValue,
	})
}

func (h *spawnHarness) requireEnabled(
	ctx context.Context,
	providerID string,
) error {
	return h.Providers.RequireEnabled(ctx, providerID)
}

func (h *spawnHarness) serveFork() func(
	argv []string,
	env []string,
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
		environ []string,
	) (
		func(),
		protocol.JSONRPCStdio,
		error,
	) {
		return apiproc.ForkApiserve(bin, argv, environ)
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

type fakeSigils struct{}

func (fakeSigils) Guard(
	_ []string,
	_ string,
	_ string,
	text string,
) string {
	return text
}

type fakeAttachments struct{}

func (fakeAttachments) Materialize(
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
	answerport.Waiter,
	error,
) {
	return nil, nil, nil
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

const (
	RecordingServerEnv = "CROWBAR_LIFECYCLE_RECORDING_SERVER"
	coreServer         = "crw"
	extensionServer    = "crw_git"
	attachedRunner     = "r1"
)

type received struct {
	Argv    []string
	Env     []string
	Session json.RawMessage
}

func (r received) Servers(
	t *testing.T,
	wire descriptor.MCPWireSpec,
) (
	names []string,
) {
	t.Helper()
	names = append(flagServers(r.Argv, wire), fileServers(t, r.Argv, wire)...)
	return append(names, sessionServers(t, r.Session)...)
}

func flagServers(
	argv []string,
	wire descriptor.MCPWireSpec,
) (
	names []string,
) {
	for _, arg := range argv {
		rest, inTable := strings.CutPrefix(arg, wire.Table+".")
		name, _, isURL := strings.Cut(rest, ".url=")
		listed := wire.Table != "" && inTable && isURL
		if listed {
			names = append(names, name)
		}
	}
	return names
}

func fileServers(
	t *testing.T,
	argv []string,
	wire descriptor.MCPWireSpec,
) (
	names []string,
) {
	t.Helper()
	at := slices.Index(argv, wire.Flag)
	if wire.File == "" || at < 0 {
		return nil
	}
	raw, err := os.ReadFile(argv[at+1])
	require.NoError(t, err)
	var config struct {
		Servers map[string]any `json:"mcpServers"`
	}
	require.NoError(t, json.Unmarshal(raw, &config))
	return slices.Sorted(maps.Keys(config.Servers))
}

func sessionServers(
	t *testing.T,
	params json.RawMessage,
) (
	names []string,
) {
	t.Helper()
	if len(params) == 0 {
		return nil
	}
	var session struct {
		Editor struct {
			Servers json.RawMessage `json:"mcp_servers"`
		} `json:"editor"`
	}
	require.NoError(t, json.Unmarshal(params, &session))
	if len(session.Editor.Servers) == 0 {
		return nil
	}
	var servers []struct {
		Name string `json:"name"`
	}
	require.NoError(t, json.Unmarshal(session.Editor.Servers, &servers), "mcp_servers must be a JSON list, got %s", session.Editor.Servers)
	for _, server := range servers {
		names = append(names, server.Name)
	}
	return names
}

func RequireTokenOnlyInEnv(
	t *testing.T,
	at received,
) {
	t.Helper()
	for _, arg := range at.Argv {
		_, quoted, named := strings.Cut(arg, ".bearer_token_env_var=")
		if !named {
			continue
		}
		name, err := strconv.Unquote(quoted)
		require.NoError(t, err)
		token := envValue(at.Env, name)
		require.NotEmpty(t, token, "%s is not in the environment", name)
		require.NotContains(t, strings.Join(at.Argv, " "), token)
	}
}

func envValue(
	environ []string,
	name string,
) (
	value string,
) {
	for _, entry := range environ {
		if found, ok := strings.CutPrefix(entry, name+"="); ok {
			value = found
		}
	}
	return value
}

type LaunchChannel struct {
	Name    string
	Receive func(t *testing.T, h *spawnHarness, d *spawn.AliasDescriptor) received
}

func DeclaredChannels(
	d *spawn.AliasDescriptor,
) (
	channels []LaunchChannel,
) {
	if _, declared := d.Surfaces[model.SurfaceTerminal]; declared {
		channels = append(channels, LaunchChannel{Name: "terminal", Receive: receiveAtTerminal})
	}
	if len(d.Runtime.API.Serve) > 0 {
		channels = append(channels, LaunchChannel{Name: "server", Receive: receiveAtServer})
	}
	delivery := d.Runtime.API.Delivery
	dialled := delivery == descriptor.APIDeliveryWebsocket || delivery == descriptor.APIDeliveryHTTP
	if dialled {
		channels = append(channels, LaunchChannel{Name: "dialled session", Receive: receiveAtDialledSession})
	}
	if len(d.Runtime.API.Attach) > 0 {
		channels = append(channels, LaunchChannel{Name: "attach", Receive: receiveAtAttach})
	}
	return channels
}

func (h *spawnHarness) launch(
	t *testing.T,
	d *spawn.AliasDescriptor,
	surface string,
) flow.Assembled {
	t.Helper()
	record := h.Records.Records["t1"]
	record.ProviderID, record.Surface = d.ID, surface
	h.Records.Records["t1"] = record
	prepared, err := h.Prepare.Run(context.Background(), "t1", d.ID, attachedRunner, step.Input{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	t.Cleanup(func() { h.Conns.Drop(attachedRunner) })
	return assembled
}

func receiveAtTerminal(
	t *testing.T,
	h *spawnHarness,
	d *spawn.AliasDescriptor,
) received {
	t.Helper()
	plan := h.launch(t, d, model.SurfaceTerminal).Plan
	return received{Argv: plan.Argv, Env: plan.Env}
}

func receiveAtServer(
	t *testing.T,
	h *spawnHarness,
	d *spawn.AliasDescriptor,
) (
	at received,
) {
	t.Helper()
	record := filepath.Join(t.TempDir(), "server.json")
	t.Setenv(RecordingServerEnv, record)
	h.ApiTransport = true
	h.Wire(t)
	h.launch(t, d, model.SurfaceChat)
	raw, err := os.ReadFile(record)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &at))
	return at
}

func receiveAtAttach(
	t *testing.T,
	h *spawnHarness,
	d *spawn.AliasDescriptor,
) received {
	t.Helper()
	receiveAtServer(t, h, d)
	served, connected := h.Conns.Get(attachedRunner)
	require.True(t, connected)
	argv := h.Transport.AttachArgv(served.Agent, served.Template)
	view := &recordingTerminal{}
	attach := attachment.NewAttach(attachment.AttachDeps{
		Conns: h.Conns, Attached: binding.NewAttached[*spawn.AliasDescriptor](), Surfaces: presence.NewSurfaces(),
		Terminal: view, Bin: FakeBinPath{}, GetRecord: h.Records.Get, HandOver: func(string) {}, Touch: untouched{},
	})
	runner := model.Runner{ID: attachedRunner, ProviderID: d.ID, CurrentChatID: "t1"}
	require.NoError(t, attach.Fork(context.Background(), runner, served, served.Template, argv, nil))
	return view.got
}

func receiveAtDialledSession(
	t *testing.T,
	h *spawnHarness,
	d *spawn.AliasDescriptor,
) received {
	t.Helper()
	gateway := peer.NewFakeWS(t)
	answer, err := json.Marshal(map[string]any{"url": gateway.URL(gateway.NewTicket()), "protocols": []string{}})
	require.NoError(t, err)
	bin := t.TempDir()
	connect := "#!/bin/sh\nprintf '%s' '" + string(answer) + "'\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, d.Runtime.API.Connect[0]), []byte(connect), 0o700))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	sessions := make(chan json.RawMessage, 1)
	go answerCalls(t.Context(), gateway, sessions)
	h.ApiTransport = true
	h.Wire(t)
	h.launch(t, d, model.SurfaceChat)
	return received{Session: <-sessions}
}

func answerCalls(
	ctx context.Context,
	gateway *peer.FakeWS,
	sessions chan<- json.RawMessage,
) {
	for {
		select {
		case frame := <-gateway.Frames:
			answerCall(gateway, frame, sessions)
		case <-ctx.Done():
			return
		}
	}
}

func answerCall(
	gateway *peer.FakeWS,
	frame []byte,
	sessions chan<- json.RawMessage,
) {
	var call struct {
		ID     json.RawMessage `json:"id"`
		Params json.RawMessage `json:"params"`
	}
	if json.Unmarshal(frame, &call) != nil || len(call.ID) == 0 {
		return
	}
	var params map[string]any
	if json.Unmarshal(call.Params, &params) == nil && params["editor"] != nil {
		sessions <- call.Params
	}
	reply, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": call.ID, "result": map[string]string{"session_id": "s-1"},
	})
	if err == nil {
		_ = gateway.Send(reply)
	}
}

type recordingTerminal struct {
	got received
}

func (r *recordingTerminal) CreateCommand(
	_ context.Context,
	_ domainterminal.Owner,
	_ string,
	argv []string,
	environ []string,
	_ func(int, string),
) (
	string,
	error,
) {
	r.got = received{Argv: argv, Env: environ}
	return "view-1", nil
}

func (r *recordingTerminal) TerminateGraceful(
	_ context.Context,
	_ string,
) error {
	return nil
}

func (r *recordingTerminal) Write(
	_ context.Context,
	_ string,
	_ []byte,
) error {
	return nil
}

type untouched struct{}

func (untouched) Touch(
	_ context.Context,
	_ string,
) {
}

type extensionServers struct{}

func (extensionServers) Names(
	_ context.Context,
	_ string,
) (
	[]string,
	error,
) {
	return []string{extensionServer}, nil
}

type loopbackListener struct{}

func (loopbackListener) URL() (
	string,
	error,
) {
	return "http://127.0.0.1:1", nil
}

func NewInjector(
	providers *FakeProviders,
) mcpinject.Injector {
	return mcpinject.New(
		extensionServers{}, providers, loopbackListener{}, mcpinject.NewRelayBindings(),
		shippedDescriptors{source: descriptor.New("")},
	)
}
