package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
)

func stepNames(
	steps []step,
) (
	names []string,
) {
	names = make([]string, len(steps))
	for i, s := range steps {
		names[i] = s.name
	}
	return names
}

func TestBuildSteps_FollowTheRFCOrder(t *testing.T) {
	assert.Equal(t, []string{
		"adapter", "bus", "repositories", "workbench", "mcp", "registry", "toolset", "hooks",
		"agent", "broker", "wasm", "extension", "migrate", "app", "reconcile", "hub", "api",
	}, stepNames(buildSteps()))
}

func TestBuildSteps_ConstructionOrderIsRecordedAndReleasedInReverse(t *testing.T) {
	j := &journal{}
	var recorded []step
	for _, s := range buildSteps() {
		recorded = append(recorded, j.record(s.name, s))
	}
	s, err := openStack(t.Context(), testEnv(t), recorded)
	require.NoError(t, err)
	require.NoError(t, s.close(context.WithoutCancel(t.Context())))

	names := stepNames(buildSteps())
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
	var seen layers
	boom := step{name: "boom", open: func(
		_ context.Context,
		_ env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		seen = in
		return in, nil, errStepFailed
	}}

	s, err := openStack(t.Context(), e, append(stepsThrough(t, "extension"), boom))

	require.ErrorIs(t, err, errStepFailed)
	assert.Nil(t, s)
	require.NotNil(t, seen.state)
	_, statErr := seen.state.Stat(".")
	assert.Error(t, statErr, "the run directory root is closed")
}

func TestBuildSteps_PublishTheHookURLBeforeAnyAgentIsBuilt(t *testing.T) {
	e := testEnv(t)
	steps := stepsThrough(t, "agent")
	agent := steps[len(steps)-1]
	var published string
	var readErr error
	var listening *hooklistener.Listener
	steps[len(steps)-1] = step{name: agent.name, open: func(
		ctx context.Context,
		e env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		published, readErr = hookurl.Read(e.home.Root())
		listening = in.hooks
		return agent.open(ctx, e, in)
	}}

	s, err := openStack(t.Context(), e, steps)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, s.close(context.WithoutCancel(t.Context()))) })

	require.NoError(t, readErr)
	require.NotNil(t, listening)
	assert.Equal(t, listening.URL(), published)
}

func stackChecks() map[string]func(
	t *testing.T,
	built layers,
) {
	return map[string]func(
		t *testing.T,
		built layers,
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
