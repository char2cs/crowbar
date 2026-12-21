package app_test

import (
	"context"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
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

func (localDisplay) Local() local.Local { return local.Local{} }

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

	assert.NotPanics(t, container.Close)
}
