package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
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
		"agent", "broker", "wasm", "extension", "migrate", "app", "reconcile", "hub", "api",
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
		"OpenRows_OpensAScopedStoreOverTheDatabase":            checkOpenRows_OpensAScopedStoreOverTheDatabase,
		"OpenAdapter_BuildsTheStores":                          checkOpenAdapter_BuildsTheStores,
		"OpenAgent_BuildsTheAgentEngine":                       checkOpenAgent_BuildsTheAgentEngine,
		"OpenAPI_BuildsTheHandler":                             checkOpenAPI_BuildsTheHandler,
		"OpenApp_AndReconcile_BuildAndBootTheApplication":      checkOpenApp_AndReconcile_BuildAndBootTheApplication,
		"OpenBroker_BuildsTheBrokerAndItsRunDirectory":         checkOpenBroker_BuildsTheBrokerAndItsRunDirectory,
		"OpenBus_BuildsTheBus":                                 checkOpenBus_BuildsTheBus,
		"OpenExtension_BuildsTheExtensionHost":                 checkOpenExtension_BuildsTheExtensionHost,
		"OpenExtension_CreatesTheDecorationTables":             checkOpenExtension_CreatesTheDecorationTables,
		"BindExtensionCrash":                                   checkBindExtensionCrash,
		"ExtensionStores_SaveAConstraintBesideIdempotencyRows": checkExtensionStores_SaveAConstraintBesideIdempotencyRows,
		"OpenHooks_ListensOnLoopback":                          checkOpenHooks_ListensOnLoopback,
		"OpenHub_BuildsTheStreamHub":                           checkOpenHub_BuildsTheStreamHub,
		"OpenMCP_BuildsTheProtocolEngine":                      checkOpenMCP_BuildsTheProtocolEngine,
		"OpenRegistry_AndToolset_BuildBothRoots":               checkOpenRegistry_AndToolset_BuildBothRoots,
		"OpenRepositories_BuildsTheRepositories":               checkOpenRepositories_BuildsTheRepositories,
		"OpenWasm_BuildsTheRuntime":                            checkOpenWasm_BuildsTheRuntime,
		"OpenWorkbench_BuildsEveryCapability":                  checkOpenWorkbench_BuildsEveryCapability,
		"MigrateSpaces_PutSpaceAndFolder":                      checkMigrateSpaces_PutSpaceAndFolder,
		"MigrateFolders_PutFolderAndMintThread":                checkMigrateFolders_PutFolderAndMintThread,
		"MigratePending_PutOperation":                          checkMigratePending_PutOperation,
		"MigrateThreads_PutThread":                             checkMigrateThreads_PutThread,
		"MigrateTerminals_SessionsLandInTheOwnersStore":        checkMigrateTerminals_SessionsLandInTheOwnersStore,
		"MigrateMoves_MoveThreadToFolder":                      checkMigrateMoves_MoveThreadToFolder,
		"MigrateDrop_PutOperation":                             checkMigrateDrop_PutOperation,
		"ImportArgs_WireEverySession":                          checkImportArgs_WireEverySession,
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
