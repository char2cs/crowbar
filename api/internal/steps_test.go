package internal

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	domainevent "github.com/char2cs/crowbar/api/internal/domain/event"
	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
	"github.com/char2cs/crowbar/api/internal/app/model/searchview"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func stepNames(
	steps []stack.Step,
) (
	names []string,
) {
	names = make([]string, len(steps))
	for i, s := range steps {
		names[i] = s.Name
	}
	return names
}

func TestBuildSteps_FollowTheRFCOrder(t *testing.T) {
	assert.Equal(t, []string{
		"adapter", "bus", "repositories", "workbench", "mcp", "registry", "toolset", "hooks",
		"agent", "broker", "wasm", "extension", "migrate", "terminals", "app", "reconcile", "hub", "api", "quit",
	}, stepNames((&Container{}).buildSteps()))
}

func TestBuildSteps_ConstructionOrderIsRecordedAndReleasedInReverse(t *testing.T) {
	j := &journal{}
	var recorded []stack.Step
	for _, s := range (&Container{}).buildSteps() {
		recorded = append(recorded, j.record(s.Name, s))
	}
	s, err := stack.Open(t.Context(), testEnv(t), recorded)
	require.NoError(t, err)
	require.NoError(t, s.Close(context.WithoutCancel(t.Context())))

	names := stepNames((&Container{}).buildSteps())
	want := make([]string, 0, 2*len(names))
	for _, name := range names {
		want = append(want, "open "+name)
	}
	for i := len(names) - 1; i >= 0; i-- {
		want = append(want, "close "+names[i])
	}
	assert.Equal(t, want, j.events)
}

func TestBuildSteps_AFailureAfterTheExtensionReleasesTheBrokerAndTheRuntime(t *testing.T) {
	e := testEnv(t)
	var seen stack.Layers
	boom := stack.Step{Name: "boom", Open: func(
		_ context.Context,
		_ stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		seen = in
		return in, nil, errStepFailed
	}}

	s, err := stack.Open(t.Context(), e, append(stepsThrough(t, &Container{}, "extension"), boom))

	require.ErrorIs(t, err, errStepFailed)
	assert.Nil(t, s)
	require.NotNil(t, seen.State)
	_, statErr := seen.State.Stat(".")
	assert.Error(t, statErr, "the run directory root is closed")
}

func TestBuildSteps_PublishTheHookURLBeforeAnyAgentIsBuilt(t *testing.T) {
	e := testEnv(t)
	c := &Container{}
	steps := stepsThrough(t, c, "agent")
	agent := steps[len(steps)-1]
	var published string
	var readErr error
	var listening *hooklistener.Listener
	steps[len(steps)-1] = stack.Step{Name: agent.Name, Open: func(
		ctx context.Context,
		e stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		published, readErr = hookurl.Read(e.Home.Root())
		listening = c.hooks
		return agent.Open(ctx, e, in)
	}}

	s, err := stack.Open(t.Context(), e, steps)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, s.Close(context.WithoutCancel(t.Context()))) })

	require.NoError(t, readErr)
	require.NotNil(t, listening)
	assert.Equal(t, listening.URL(), published)
}

func stackChecks() map[string]func(
	t *testing.T,
	built builtStack,
) {
	return map[string]func(
		t *testing.T,
		built builtStack,
	){
		"OpenApp_AndReconcile_BuildAndBootTheApplication": checkOpenApp_AndReconcile_BuildAndBootTheApplication,
		"OpenHooks_ListensOnLoopback":                     checkOpenHooks_ListensOnLoopback,
		"OpenHub_BuildsTheStreamHub":                      checkOpenHub_BuildsTheStreamHub,
		"OpenAPI_BuildsTheHandler":                        checkOpenAPI_BuildsTheHandler,
	}
}

func TestFullStack(
	t *testing.T,
) {
	built := fullLayers(t)
	for name, check := range stackChecks() {
		t.Run(name, func(t *testing.T) { check(t, built) })
	}
}

func checkOpenHooks_ListensOnLoopback(
	t *testing.T,
	built builtStack,
) {
	t.Helper()
	assert.Contains(t, built.hooks.URL(), "http://127.0.0.1:")
}

func checkOpenHub_BuildsTheStreamHub(
	t *testing.T,
	built builtStack,
) {
	t.Helper()
	assert.NotNil(t, built.hub)
}

func checkOpenAPI_BuildsTheHandler(
	t *testing.T,
	built builtStack,
) {
	t.Helper()
	assert.NotNil(t, built.api)
}

func checkOpenApp_AndReconcile_BuildAndBootTheApplication(
	t *testing.T,
	built builtStack,
) {
	t.Helper()
	assert.NotNil(t, built.App)
}

func testEnv(
	t *testing.T,
) stack.Env {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	return stack.Env{
		Config: option.Config{Clock: system.NewClock(), Budget: system.NewClock()}, Home: h, Address: "unix://" + h.Socket(), CrowbarBin: "/bin/crowbar",
		Clock: system.NewClock(), Budget: system.NewClock(), Logger: slog.Default(), Perf: perf.New(), Gate: http.NotFoundHandler(), Migration: migratetest.NoPostOpen(),
	}
}

func stepsThrough(
	t *testing.T,
	c *Container,
	last string,
) []stack.Step {
	t.Helper()
	all := c.buildSteps()
	at := slices.IndexFunc(all, func(s stack.Step) bool { return s.Name == last })
	require.GreaterOrEqual(t, at, 0, last)
	return all[:at+1]
}

type builtStack struct {
	stack.Layers
	hooks *hooklistener.Listener
	hub   stream.Hub
	api   *crowbarapi.Container
}

func fullLayers(
	t *testing.T,
) builtStack {
	t.Helper()
	root, err := os.MkdirTemp("", "internal-steps")
	require.NoError(t, err)
	h, err := home.At(root)
	require.NoError(t, err)
	e := testEnv(t)
	e.Home, e.Address = h, "unix://"+h.Socket()
	c := &Container{}
	opened, err := stack.Open(context.Background(), e, c.buildSteps())
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, opened.Close(context.Background()))
		assert.NoError(t, os.RemoveAll(root))
	})
	return builtStack{Layers: opened.Layers, hooks: c.hooks, hub: c.hub, api: c.api}
}

type journal struct {
	events []string
}

var errStepFailed = errors.New("step failed")

func failClose(
	context.Context,
) error {
	return errStepFailed
}

func closing(
	shut stack.Closer,
) func(
	context.Context,
	stack.Env,
	stack.Layers,
) (
	stack.Layers,
	stack.Closer,
	error,
) {
	return func(
		_ context.Context,
		_ stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		return in, shut, nil
	}
}

func (j *journal) steps(
	names ...string,
) (
	steps []stack.Step,
) {
	steps = make([]stack.Step, len(names))
	for i, name := range names {
		steps[i] = stack.Step{Name: name, Open: closing(func(context.Context) error {
			j.events = append(j.events, "close "+name)
			return nil
		})}
	}
	return steps
}

func (j *journal) closes() (closes []string) {
	for _, event := range j.events {
		if strings.HasPrefix(event, "close ") {
			closes = append(closes, event)
		}
	}
	return closes
}

func (j *journal) record(
	name string,
	next stack.Step,
) stack.Step {
	return stack.Step{Name: name, Open: func(
		ctx context.Context,
		e stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		j.events = append(j.events, "open "+name)
		out, shut, err := next.Open(ctx, e, in)
		if err != nil {
			return out, nil, err
		}
		return out, j.closer(name, shut), nil
	}}
}

func (j *journal) closer(
	name string,
	shut stack.Closer,
) stack.Closer {
	return func(ctx context.Context) error {
		j.events = append(j.events, "close "+name)
		if shut == nil {
			return nil
		}
		return shut(ctx)
	}
}

func TestAKeptChat_FilesSearchDocumentsTerminalAndAgentAreInOneDirectory(t *testing.T) {
	ctx := t.Context()
	l := fullLayers(t)
	rowDir := keptRowDirectory(t)
	chat := keptChat(t, l, rowDir)

	remover := structure.NewSubtreeRemover(l.Repos.Folder, l.Agent.Engagement, l.Agent.ThreadEditor, l.Repos.Space.Reader)
	require.NoError(t, remover.RemoveWithThreads(ctx, "git", keptSpace, "run"))

	cwd, err := l.Agent.ThreadReader.Cwd(ctx, chat)
	require.NoError(t, err)
	nodes, err := l.App.Access.FileViewer.Tree(ctx, chat, ".")
	require.NoError(t, err)
	found, err := l.App.Access.Search.Search(ctx, chat, searchview.RequestView{Query: "needle"})
	require.NoError(t, err)
	doc, err := l.App.Access.DocumentReader.Read(ctx, documentview.Ref{ThreadID: chat, Path: keptFile}, documentview.TransportRemote)
	require.NoError(t, err)
	assert.Equal(t, rowDir, cwd)
	require.Len(t, nodes, 1)
	assert.Equal(t, keptFile, nodes[0].Name)
	assert.NotEmpty(t, found.Results)
	assert.Equal(t, "needle", doc.Content)
	assert.True(t, terminalSees(t, l, chat, keptFile))
	awaitWatched(t, l, chat, rowDir)
}

func awaitWatched(
	t *testing.T,
	l builtStack,
	chat string,
	dir string,
) {
	t.Helper()
	ctx := t.Context()
	changed := make(chan struct{}, 1)
	require.NoError(t, l.Bus.Subscribe(ctx, "kept-chat", map[string]int64{}, tellingOfKept(changed)))
	require.NoError(t, l.App.Access.FileViewer.Watch(ctx, chat, "kept"))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "written-later"), nil, 0o600))
	<-changed
}

func tellingOfKept(
	changed chan<- struct{},
) func(context.Context, domainevent.Fact) error {
	return func(
		_ context.Context,
		fact domainevent.Fact,
	) error {
		ofKept := fact.Name == domainevent.FsChanged && fact.Target == "kept"
		if ofKept && len(changed) == 0 {
			changed <- struct{}{}
		}
		return nil
	}
}

const (
	keptSpace = "5a1f0c52-8a4e-4a55-9a38-1f1f3d1f4f01"
	keptFile  = "in-row.txt"
)

func keptRowDirectory(
	t *testing.T,
) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, keptFile), []byte("needle"), 0o600))
	return dir
}

func keptChat(
	t *testing.T,
	l builtStack,
	rowDir string,
) string {
	t.Helper()
	ctx := t.Context()
	_, err := l.Repos.Space.Creator.Create(ctx, keptSpace, "Demo", t.TempDir())
	require.NoError(t, err)
	row, err := l.Repos.Folder.Extension.Folders.Upsert(ctx, "git", owned.Spec{
		SpaceID: keptSpace, Key: "run", Path: rowDir, State: domainfolder.Ready(),
	}, 0)
	require.NoError(t, err)
	const chat = "5a1f0c52-8a4e-4a55-9a38-1f1f3d1f4f02"
	_, err = l.Agent.ThreadEditor.Create(ctx, engineagent.ThreadSpec{
		ID: chat, SpaceID: keptSpace, Folder: row.ID, ProviderID: "claude", Surface: engineagent.SurfaceChat,
	})
	require.NoError(t, err)
	_, err = l.Agent.ThreadEditor.Fail(ctx, chat, "never started")
	require.NoError(t, err)
	said, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, "T1", "", prompt.UserMessage{
		RequestID: "r1", Text: "hello", Origin: prompt.OriginCrowbar,
	})
	require.NoError(t, err)
	settled, err := ledgerrow.NewRow(ledgerrow.KindPromptSettled, "", "", prompt.Settled{RequestID: "r1", Consumed: true})
	require.NoError(t, err)
	_, _, err = l.Adapters.Ledger().Append(ctx, chat, said, settled)
	require.NoError(t, err)
	return chat
}

func terminalSees(
	t *testing.T,
	l builtStack,
	chat string,
	name string,
) bool {
	t.Helper()
	ctx := t.Context()
	sessionID, err := l.App.Access.TerminalLauncher.CreateForThread(ctx, chat, "")
	require.NoError(t, err)
	question := "test -f " + name + " && echo IN''ROW || echo OUT''ROW\n"
	require.NoError(t, l.Bench.Terminal.Write(ctx, sessionID, []byte(question)))
	answer := ""
	require.NoError(t, l.Bench.Terminal.AwaitScreen(ctx, sessionID, func(screen domainterminal.ScreenState) bool {
		answer = regexp.MustCompile("INROW|OUTROW").FindString(screen.Text)
		return answer != ""
	}))
	return answer == "INROW"
}
