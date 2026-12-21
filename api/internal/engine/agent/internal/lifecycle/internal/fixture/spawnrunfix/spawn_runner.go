package spawnrunfix

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/fork"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/abandonfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiprocfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiservefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/launchfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/processfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/renderfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type shippedDescriptors struct {
	source *descriptor.Registry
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

type fakeWake struct {
	Woken atomic.Int32
}

func (w *fakeWake) Wake() {
	w.Woken.Add(1)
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

type spawnHarness struct {
	home      string
	cwd       string
	Store     *preparefix.FakeLedger
	Records   *preparefix.FakeRecords
	Providers *preparefix.FakeProviders
	Terminal  *processfix.FakeTerminal
	Dirs      *renderfix.FakeDirs
	Exits     *processfix.FakeExits
	Conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Live      table.Table[runlive.RunnerExit]
	Wake      *fakeWake
	Carried   *fakeCarried
	Injection *abandonfix.FakeInjections
	Prepare   prepare.SpawnPrepare
	Assemble  assemble.SpawnAssemble
	Launcher  spawnrun.SpawnLauncher
	Fork      fork.SpawnFork
	Recorder  record.SpawnRecorder
	Failure   spawnrun.SpawnFailure
	Runner    spawnrun.SpawnRunner

	ApiTransport bool
}

func NewSpawnHarness(
	t *testing.T,
) (
	h *spawnHarness,
) {
	t.Helper()
	h = &spawnHarness{
		home: t.TempDir(), cwd: t.TempDir(), Store: preparefix.NewFakeLedger(), Providers: &preparefix.FakeProviders{}, Terminal: &processfix.FakeTerminal{},
		Dirs: &renderfix.FakeDirs{}, Exits: &processfix.FakeExits{}, Conns: connfix.NewConns(), Live: table.NewTable[runlive.RunnerExit](),
		Wake: &fakeWake{}, Carried: &fakeCarried{}, Injection: &abandonfix.FakeInjections{},
	}
	h.Records = &preparefix.FakeRecords{Records: map[string]modelrecord.Record{
		"t1": {ID: "t1", SpaceID: "sp", Cwd: h.cwd, ProviderID: "codex", Model: "gpt", PermissionLevel: "ask"},
	}}
	h.Wire(t)
	return h
}

func (h *spawnHarness) Wire(
	t *testing.T,
) {
	t.Helper()
	cfg := spawnsite.SpawnConfig{Home: h.home, DaemonHost: "127.0.0.1:1", CrowbarBin: "crowbar", NoAPITransport: !h.ApiTransport}
	descriptors := shippedDescriptors{source: descriptor.New(t.TempDir())}
	surfaces := presence.NewSurfaces()
	divider := workdir.NewRunnerDivider(h.Store)
	abandonValue := abandon.NewSpawnAbandon(h.Conns, h.Injection, surfaces, h.Dirs)
	losses := resume.NewLosses(h.Store, h.Live, h.Conns)
	pump := apiserve.NewPump(FakeHooks{}, FakeAnswers{}, sessionfix.FailingAgents{}, conn.NewConnlossHandler(h.Conns))
	transport := apiserve.NewTransport(
		apiserve.NewStart(cfg, apiservefix.FakePlan{}, h.Conns, apiservefix.FakeOrigins{}, h.serveBin()),
		apiserve.NewSession(h.Conns, losses), pump, apiservefix.FakePlan{}, divider,
	)
	teardown := abandon.NewSpawnTeardown(h.Terminal, h.Conns)
	_, _, ender := process.NewEnder(h.Terminal, binding.NewAttached[*spawn.AliasDescriptor](), h.Conns, h.Live, h.Exits)
	h.Prepare = prepare.NewSpawnPrepare(
		prepare.NewSpawnChecks(h.Providers, preparefix.FakeThreadContexts{}, h.Records, h.Store),
		render.NewSpawnSite(h.home, h.Dirs, renderfix.FakePaths{}), descriptors, h.Store, fakeSigils{}, fakeAttachments{}, abandonValue,
	)
	h.Assemble = assemble.NewSpawnAssemble(
		apiservefix.FakePlan{}, render.NewSpawnRender(cfg, renderfix.FakeTokens{}, renderfix.FakePaths{}, renderfix.FakeHookURL{}, renderfix.FakePromptTexts{}), launch.NewSpawnPlanner(&launchfix.FakeInjector{Injection: mcpinject.Injection{}}, apiprocfix.FakeBinPath{}),
		transport, h.Injection, h.Live, surfaces, divider, abandonValue,
	)
	h.Fork = fork.NewSpawnFork(
		h.Terminal, h.Conns, h.Live, h.Exits, abandonValue, teardown,
		apiserve.NewPush(h.Conns), conn.NewApiserveWatch(h.Conns), losses,
	)
	h.Recorder = record.NewSpawnRecorder(
		h.Store, h.Live, h.Records, &sessionfix.FakeRetirer{}, divider, h.Wake, h.Carried, resumefix.FakeSnapshots{}, teardown, h.Exits,
	)
	h.Launcher = spawnrun.NewSpawnLauncher(h.Store, apiservefix.FakePlan{}, h.Fork, h.Recorder, abandonValue, h.Injection)
	h.Failure = spawnrun.NewSpawnFailure(h.Store, h.Live, ender, losses, resumefix.FakeSnapshots{})
	h.Runner = spawnrun.NewSpawnRunner(
		lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()), progress.NewPhases(resumefix.FakeSnapshots{}),
		h.Records, h.Providers, descriptors, h.Prepare, h.Assemble, h.Launcher, h.Failure,
	)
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
