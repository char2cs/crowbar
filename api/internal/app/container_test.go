package app_test

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterdocument "github.com/char2cs/crowbar/api/internal/adapter/extension/document"
	"github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	enginebus "github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

type wallClock struct{}

func (wallClock) Now() time.Time {
	return time.Now()
}

func (wallClock) After(
	d time.Duration,
) <-chan time.Time {
	return time.After(d)
}

type quietAlarm struct{}

func (quietAlarm) Arm(
	time.Time,
) error {
	return nil
}

func (quietAlarm) Fired() <-chan struct{} {
	return nil
}

func (quietAlarm) Close() error {
	return nil
}

func noAlarms() wire.Stores {
	return wire.Stores{Alarms: memory.NewBackend(func(held record.Alarm) string { return held.ID })}
}

type quietZone struct{}

func (quietZone) Resolve(
	string,
) (
	time.Time,
	error,
) {
	return time.Time{}, nil
}

func (quietZone) Wall(
	time.Time,
) string {
	return ""
}

func (quietZone) Changed() <-chan struct{} {
	return nil
}

type fixedIDs struct{}

func (fixedIDs) New() string {
	return "id"
}

type osFiles struct{}

func (osFiles) Exists(
	path string,
) (
	bool,
	error,
) {
	_, err := os.Stat(path)
	return err == nil, nil
}

func (osFiles) Resolve(
	path string,
) (
	resolved string,
	err error,
) {
	return filepath.EvalSymlinks(path)
}

func (osFiles) Stat(
	name string,
) (
	fs.FileInfo,
	error,
) {
	return os.Stat(name)
}

func newRepositories(
	t *testing.T,
) *app.Repositories {
	t.Helper()
	adapters, err := adapter.New(adapter.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapters.Close() })
	repos, err := app.NewRepositories(t.Context(), adapters, wallClock{})
	require.NoError(t, err)
	t.Cleanup(repos.Close)
	return repos
}

type localDisplay struct{}

func (localDisplay) Display(
	domainextension.ID,
) (
	name string,
	enabled bool,
) {
	return "", false
}

func (localDisplay) Local() local.Local { return nil }

type idleProcess struct{}

func (idleProcess) Boot(
	context.Context,
) (
	blamed []domainextension.ID,
	err error,
) {
	return nil, nil
}

func (idleProcess) Drain(
	context.Context,
	domainextension.ID,
) error {
	return nil
}

func (idleProcess) Shutdown(
	context.Context,
) error {
	return nil
}

func newContainer(
	t *testing.T,
) *app.Container {
	t.Helper()
	reg := registry.New(nil, nil, nil)
	container, err := app.New(app.Inputs{
		Repositories: newRepositories(t),
		Engines:      &engine.Container{Agents: &agent.Agent{}, Extensions: extension.Extension{Display: localDisplay{}, Process: idleProcess{}}, MCP: mcp.New("test")},
		Registry:     reg,
		Toolset:      toolset.New(registry.NewToolServers(reg)),
		Clock:        wallClock{},
		Identifiers:  fixedIDs{},
		Files:        osFiles{},
		Home:         t.TempDir(),
		StateRoot:    t.TempDir(),
	})
	require.NoError(t, err)
	return container
}

func reflectOf(
	v any,
) reflect.Value {
	return reflect.Indirect(reflect.ValueOf(v))
}

func assertWired(
	t *testing.T,
	value reflect.Value,
	path string,
) {
	t.Helper()
	nilable := []reflect.Kind{reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice}
	if slices.Contains(nilable, value.Kind()) {
		assert.False(t, value.IsNil(), path)
		return
	}
	if value.Kind() != reflect.Struct {
		return
	}
	for i := range value.NumField() {
		assertWired(t, value.Field(i), path+"."+value.Type().Field(i).Name)
	}
}

func TestNew_AssemblesEveryLayer(t *testing.T) {
	container := newContainer(t)

	assert.NotNil(t, container.Repositories)
	assert.NotNil(t, container.Flows)
}

func TestContainer_CloseBeforeStartIsSafe(t *testing.T) {
	container := newContainer(t)

	assert.NotPanics(t, func() { container.Close(t.Context()) })
}

func TestEnableCancelsAQueuedUninstall(t *testing.T) {
	home := t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	adapters, err := adapter.New(adapter.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapters.Close() })
	repos, err := app.NewRepositories(t.Context(), adapters, wallClock{})
	require.NoError(t, err)
	t.Cleanup(repos.Close)
	db := adapters.Store(adapter.Extension)
	records, err := adapterdocument.New(db, "registry_records", func(r registry.Record) domainextension.ID { return r.ID })
	require.NoError(t, err)
	books, err := adapterdocument.New(db, "registry_books", func(b registry.Book) domainextension.ID { return b.Extension })
	require.NoError(t, err)
	reg := registry.New(records, books, nil)
	state, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = state.Close() })
	host := extension.New(t.Context(), wire.Ports{Clock: system.NewClock(), Alarms: quietAlarm{}, Zone: quietZone{}, Stores: noAlarms(), Registry: reg, Logger: logger, Home: home, State: state})
	t.Cleanup(func() { _ = host.Process.Shutdown(t.Context()) })
	container, err := app.New(app.Inputs{
		Repositories: repos,
		Engines:      &engine.Container{Agents: &agent.Agent{}, Extensions: host, MCP: mcp.New("test")},
		Registry:     reg,
		Toolset:      toolset.New(registry.NewToolServers(reg)),
		Clock:        wallClock{},
		Identifiers:  fixedIDs{},
		Files:        osFiles{},
		Home:         t.TempDir(),
		StateRoot:    t.TempDir(),
	})
	require.NoError(t, err)
	requests := local.New(home, "")
	require.NoError(t, requests.RequestUninstall("alpha", "1.0.0", "d"))
	incoming := host.Display.Local()
	queued, err := incoming.Pending(t.Context())
	require.NoError(t, err)
	require.Len(t, queued, 1)

	require.Error(t, container.Usecases.ExtensionPower.Enable(t.Context(), "alpha", "local"))

	left, err := incoming.Pending(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left)
}

type verifyingRunners struct{}

func (verifyingRunners) Verify(
	context.Context,
	string,
	string,
) (
	agent.Caller,
	error,
) {
	return agent.Caller{}, nil
}

func (verifyingRunners) VerifyRelay(
	context.Context,
	string,
	string,
) (
	agent.Caller,
	error,
) {
	return agent.Caller{}, nil
}

func (verifyingRunners) ToolsEnabled(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func (verifyingRunners) VerifyHook(
	string,
	string,
) error {
	return nil
}

func (verifyingRunners) Hook(
	context.Context,
	string,
	string,
	string,
	[]byte,
	agent.Channel,
) (
	agent.HookReply,
	error,
) {
	return agent.HookReply{}, nil
}

func (verifyingRunners) DeadLetterCount(
	context.Context,
) (
	int,
	error,
) {
	return 0, nil
}

type noOpenSpaces struct{}

func (noOpenSpaces) Open(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func discardFact(
	context.Context,
	any,
	[]byte,
) error {
	return nil
}

func openBus(
	t *testing.T,
) *enginebus.Bus {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	held, err := log.New(db, db)
	require.NoError(t, err)
	opened := enginebus.New(held, held, noOpenSpaces{}, map[string]port.Source{}, discardFact, wallClock{})
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	return opened
}

func TestContainer_StartTellsAnOpenStreamThatItsToolsChanged(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	adapters, err := adapter.New(adapter.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapters.Close() })
	repos, err := app.NewRepositories(t.Context(), adapters, wallClock{})
	require.NoError(t, err)
	t.Cleanup(repos.Close)
	db := adapters.Store(adapter.Extension)
	records, err := adapterdocument.New(db, "registry_records", func(r registry.Record) domainextension.ID { return r.ID })
	require.NoError(t, err)
	books, err := adapterdocument.New(db, "registry_books", func(b registry.Book) domainextension.ID { return b.Extension })
	require.NoError(t, err)
	reg := registry.New(records, books, nil)
	state, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = state.Close() })
	host := extension.New(t.Context(), wire.Ports{Clock: system.NewClock(), Alarms: quietAlarm{}, Zone: quietZone{}, Stores: noAlarms(), Registry: reg, Logger: logger, Home: t.TempDir(), State: state})
	t.Cleanup(func() { _ = host.Process.Shutdown(context.Background()) })
	events := openBus(t)
	container, err := app.New(app.Inputs{
		Repositories: repos,
		Engines: &engine.Container{
			Agents: &agent.Agent{Runners: verifyingRunners{}}, Extensions: host, MCP: mcp.New("test"), Bus: events,
		},
		Registry:    reg,
		Toolset:     toolset.New(registry.NewToolServers(reg)),
		Clock:       wallClock{},
		Identifiers: fixedIDs{},
		Files:       osFiles{},
		Home:        t.TempDir(),
		StateRoot:   t.TempDir(),
	})
	require.NoError(t, err)
	require.NoError(t, container.Start(t.Context()))
	t.Cleanup(func() { container.Close(context.Background()) })
	notices, err := container.Access.RunnerMCP.Stream(t.Context(), mcpview.Request{Server: "crw_git"})
	require.NoError(t, err)

	require.NoError(t, events.Append(t.Context(), event.Fact{ID: "f1", Name: event.ExtensionChanged, Target: "git"}))

	select {
	case notice := <-notices:
		assert.JSONEq(t, `{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`, string(notice))
	case <-time.After(5 * time.Second):
		t.Fatal("the tool change did not reach the open stream")
	}
}
