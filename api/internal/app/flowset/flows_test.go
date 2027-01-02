package flowset_test

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/app/flowset"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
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

type fixedIDs struct{}

func (fixedIDs) New() string {
	return "id"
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

func newFlows(
	t *testing.T,
) *flowset.Flows {
	t.Helper()
	flows, _ := newFlowsWith(t, extension.Extension{Display: localDisplay{}, Process: idleProcess{}})
	return flows
}

func newFlowsWith(
	t *testing.T,
	host extension.Extension,
) (
	flows *flowset.Flows,
	repos *dependency.Repositories,
) {
	t.Helper()
	adapters, err := adapter.New(adapter.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapters.Close() })
	repos, err = dependency.NewRepositories(t.Context(), adapters, wallClock{})
	require.NoError(t, err)
	t.Cleanup(repos.Close)
	reg := registry.New(nil, nil, nil)
	return flowset.New(dependency.Inputs{
		Repositories: repos,
		Engines:      &engine.Container{Agents: &agent.Agent{}, Extensions: host, MCP: mcp.New("test")},
		Registry:     reg,
		Toolset:      toolset.New(registry.NewToolServers(reg)),
		Clock:        wallClock{},
		Identifiers:  fixedIDs{},
		Files:        system.NewPaths(),
		Home:         t.TempDir(),
		StateRoot:    t.TempDir(),
	}), repos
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

func TestNew_WiresEveryFlow(t *testing.T) {
	flows := newFlows(t)

	assertWired(t, reflectOf(flows.Structure), "Structure")
	assertWired(t, reflectOf(flows.Newthread), "Newthread")
	assertWired(t, reflectOf(flows.Extension), "Extension")
	assertWired(t, reflectOf(flows.Reconcile), "Reconcile")
}
