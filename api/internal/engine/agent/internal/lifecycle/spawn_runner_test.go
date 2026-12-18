package lifecycle_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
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
	woken atomic.Int32
}

func (w *fakeWake) Wake() {
	w.woken.Add(1)
}

type fakeCarried struct {
	committed []string
}

func (c *fakeCarried) Commit(
	_ context.Context,
	threadID string,
	selectedModel string,
	effort string,
) error {
	c.committed = append(c.committed, threadID+"/"+selectedModel+"/"+effort)
	return nil
}

type spawnHarness struct {
	home      string
	cwd       string
	store     *fakeLedger
	records   *fakeRecords
	providers *fakeProviders
	terminal  *fakeTerminal
	dirs      *fakeDirs
	exits     *fakeExits
	conns     *lifecycle.RunnerConns
	live      *lifecycle.RunnerLive
	wake      *fakeWake
	carried   *fakeCarried
	injection *fakeInjections
	prepare   *lifecycle.SpawnPrepare
	assemble  *lifecycle.SpawnAssemble
	launcher  *lifecycle.SpawnLauncher
	fork      *lifecycle.SpawnFork
	recorder  *lifecycle.SpawnRecorder
	failure   *lifecycle.SpawnFailure
	runner    *lifecycle.SpawnRunner

	apiTransport bool
}

func newSpawnHarness(
	t *testing.T,
) (
	h *spawnHarness,
) {
	t.Helper()
	h = &spawnHarness{
		home: t.TempDir(), cwd: t.TempDir(), store: newFakeLedger(), providers: &fakeProviders{}, terminal: &fakeTerminal{},
		dirs: &fakeDirs{}, exits: &fakeExits{}, conns: newConns(), live: table.NewTable[lifecycle.RunnerExit](),
		wake: &fakeWake{}, carried: &fakeCarried{}, injection: &fakeInjections{},
	}
	h.records = &fakeRecords{records: map[string]record.Record{
		"t1": {ID: "t1", SpaceID: "sp", Cwd: h.cwd, ProviderID: "codex", Model: "gpt", PermissionLevel: "ask"},
	}}
	h.wire(t)
	return h
}

func (h *spawnHarness) wire(
	t *testing.T,
) {
	t.Helper()
	cfg := lifecycle.SpawnConfig{Home: h.home, DaemonHost: "127.0.0.1:1", CrowbarBin: "crowbar", NoAPITransport: !h.apiTransport}
	descriptors := shippedDescriptors{source: descriptor.New(t.TempDir())}
	surfaces := surface.NewSurfaces()
	divider := lifecycle.NewRunnerDivider(h.store)
	abandon := lifecycle.NewSpawnAbandon(h.conns, h.injection, surfaces, h.dirs)
	losses := lifecycle.NewResumeLosses(h.store, h.live, h.conns)
	pump := lifecycle.NewApiservePump(fakeHooks{}, fakeAnswers{}, failingAgents{}, lifecycle.NewConnlossHandler(h.conns))
	transport := lifecycle.NewApiserveTransport(
		lifecycle.NewApiserveStart(cfg, fakePlan{}, h.conns, fakeOrigins{}, h.serveBin()),
		lifecycle.NewApiserveSession(h.conns, losses), pump, fakePlan{}, divider,
	)
	teardown := lifecycle.NewSpawnTeardown(h.terminal, h.conns)
	ender := lifecycle.NewProcessEnder(h.terminal, attached.NewAttached[*spawn.AliasDescriptor](), h.conns, h.live, h.exits)
	h.prepare = lifecycle.NewSpawnPrepare(
		lifecycle.NewSpawnChecks(h.providers, fakeThreadContexts{}, h.records, h.store),
		lifecycle.NewSpawnSite(h.home, h.dirs, fakePaths{}), descriptors, h.store, fakeSigils{}, fakeAttachments{}, abandon,
	)
	h.assemble = lifecycle.NewSpawnAssemble(
		fakePlan{}, lifecycle.NewSpawnRender(cfg, fakeTokens{}, fakePaths{}, fakeHookURL{}, fakePromptTexts{}), lifecycle.NewSpawnPlanner(&fakeInjector{injection: mcpinject.Injection{}}, fakeBinPath{}),
		transport, h.injection, h.live, surfaces, divider, abandon,
	)
	h.fork = lifecycle.NewSpawnFork(
		h.terminal, h.conns, h.live, h.exits, abandon, teardown,
		lifecycle.NewApiservePush(h.conns), lifecycle.NewApiserveWatch(h.conns), losses,
	)
	h.recorder = lifecycle.NewSpawnRecorder(
		h.store, h.live, h.records, &fakeRetirer{}, divider, h.wake, h.carried, fakeSnapshots{}, teardown, h.exits,
	)
	h.launcher = lifecycle.NewSpawnLauncher(h.store, fakePlan{}, h.fork, h.recorder, abandon, h.injection)
	h.failure = lifecycle.NewSpawnFailure(h.store, h.live, ender, losses, fakeSnapshots{})
	h.runner = lifecycle.NewSpawnRunner(
		hold.NewHolds(hold.NewLocks(), hold.NewParks()), phase.NewPhases(fakeSnapshots{}),
		h.records, h.providers, descriptors, h.prepare, h.assemble, h.launcher, h.failure,
	)
}

type fakeHooks struct{}

func (fakeHooks) Hook(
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

type fakeAnswers struct{}

func (fakeAnswers) Await(
	_ context.Context,
	_ string,
) (
	[]byte,
	error,
) {
	return nil, nil
}

func TestSpawnRunnerStartLaunchesATerminalRunner(t *testing.T) {
	h := newSpawnHarness(t)
	runnerID, err := h.runner.Start(context.Background(), "t1", "codex")
	require.NoError(t, err)
	require.NotEmpty(t, runnerID)
	require.Len(t, h.terminal.created, 1)
	require.Contains(t, h.store.kinds(), transcript.LedgerKindRunnerStarted)
	view, ok := h.live.View("t1")
	require.True(t, ok)
	require.True(t, view.Started)
	require.Equal(t, "term-1", view.Runner.TerminalSession)
	require.Equal(t, int32(1), h.wake.woken.Load())
	require.Len(t, h.records.applied, 1)
}

func TestSpawnRunnerStartFailures(t *testing.T) {
	tests := []struct {
		name      string
		providers *fakeProviders
		terminal  *fakeTerminal
	}{
		{name: "provider disabled", providers: &fakeProviders{requireErr: errors.New("off")}, terminal: &fakeTerminal{}},
		{name: "terminal cannot create the command", providers: &fakeProviders{}, terminal: &fakeTerminal{createErr: errors.New("x")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newSpawnHarness(t)
			h.providers, h.terminal = tc.providers, tc.terminal
			h.wire(t)
			_, err := h.runner.Start(context.Background(), "t1", "codex")
			require.Error(t, err)
			_, live := h.live.View("t1")
			require.False(t, live)
		})
	}
}

func TestSpawnRunnerStartUnknownThread(t *testing.T) {
	h := newSpawnHarness(t)
	_, err := h.runner.Start(context.Background(), "nope", "codex")
	require.Error(t, err)
}

func TestSpawnRunnerOpenSkipsThreadsWithoutATerminalSurface(t *testing.T) {
	h := newSpawnHarness(t)
	runnerID, err := h.runner.Open(context.Background(), "t1", "codex")
	require.NoError(t, err)
	require.Empty(t, runnerID)
	require.Empty(t, h.terminal.created)
}

func TestSpawnRunnerSpawnUsesThePreallocatedRunnerID(t *testing.T) {
	h := newSpawnHarness(t)
	got, err := h.runner.Spawn(context.Background(), "t1", "codex", lifecycle.SpawnInput{
		RunnerID: "r-fixed", Selection: &selection.Selection{Model: "gpt", Effort: "high"},
	})
	require.NoError(t, err)
	require.Equal(t, "r-fixed", got)
}
