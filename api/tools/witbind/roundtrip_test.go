//go:build roundtrip

package main

import (
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

const (
	guestWasm   = "testdata/roundtrip/guest.wasm"
	serveIface  = "roundtrip"
	serveArgs   = "[]"
	serveDone   = `"done"`
	trapName    = "trap"
	migrateFrom = uint32(7)
)

func newHost(t *testing.T) *roundtrip.Host {
	t.Helper()
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	t.Cleanup(func() { _ = engine.Close(ctx) })
	host, err := roundtrip.Load(ctx, engine, guestWasm)
	require.NoError(t, err)
	t.Cleanup(func() { _ = host.Close(ctx) })
	return host
}

func serve(
	t *testing.T,
	host *roundtrip.Host,
	scenario string,
) bindings.Result[string, bindings.Error] {
	t.Helper()
	result, err := host.Guest.Serve(context.Background(), serveIface, scenario, serveArgs, roundtrip.FullContext())
	require.NoError(t, err)
	return result
}

func TestRoundtripImportsThroughGuest(t *testing.T) {
	scenarios := []string{
		"calls", "constraints", "decorations", "errors", "events", "folders", "fs", "interop", "log",
		"migration", "net", "operations", "process", "secret", "settings", "spaces", "storage", "threads", "wasi",
	}
	for _, scenario := range scenarios {
		t.Run(scenario, func(t *testing.T) {
			host := newHost(t)
			result := serve(t, host, scenario)
			assert.Empty(t, host.Verifier.Failures())
			assert.Equal(t, bindings.Result[string, bindings.Error]{Ok: serveDone}, result)
		})
	}
}

func TestRoundtripFoldersUpsertAndToggleKind(t *testing.T) {
	host := newHost(t)
	assert.Equal(t, bindings.Result[string, bindings.Error]{Ok: serveDone}, serve(t, host, "folders"))
	items, err := host.Guest.Slot(context.Background(), "surface", roundtrip.AllContexts())
	require.NoError(t, err)
	assert.Equal(t, roundtrip.SlotItems(), items)
}

func TestRoundtripUnknownScenario(t *testing.T) {
	host := newHost(t)
	assert.Equal(t,
		bindings.Result[string, bindings.Error]{Err: bindings.ErrorNotFound{Value: "missing"}, Failed: true},
		serve(t, host, "missing"),
	)
}

func TestRoundtripOperationsAndProcessResources(t *testing.T) {
	host := newHost(t)
	require.Equal(t, bindings.Result[string, bindings.Error]{Ok: serveDone}, serve(t, host, "operations"))
	require.Equal(t, bindings.Result[string, bindings.Error]{Ok: serveDone}, serve(t, host, "process"))
	failed := "bad"
	assert.Equal(t, []bindings.OperationsOutcome{
		bindings.OperationsOutcomeSucceeded{Value: ptrString("r")},
		bindings.OperationsOutcomeSucceeded{},
		bindings.OperationsOutcomeFailed{Value: failed},
	}, host.Operations.Finished())
	assert.Equal(t, 3, host.Operations.Drops())
	assert.Equal(t, 1, host.Process.Kills())
	assert.Equal(t, 1, host.Process.Drops())
}

func TestRoundtripLogReachesHost(t *testing.T) {
	host := newHost(t)
	require.Equal(t, bindings.Result[string, bindings.Error]{Ok: serveDone}, serve(t, host, "log"))
	assert.Equal(t,
		[]bindings.LogLevel{bindings.LogLevelDebug, bindings.LogLevelInfo, bindings.LogLevelWarn, bindings.LogLevelError},
		host.Log.Levels(),
	)
	statuses := host.Log.Statuses()
	require.Len(t, statuses, 1)
	tones := make([]bindings.Tone, 0, len(statuses[0]))
	for _, line := range statuses[0] {
		tones = append(tones, line.F0)
	}
	assert.Equal(t, roundtrip.AllTones(), tones)
}

func TestRoundtripGuestExports(t *testing.T) {
	ctx := context.Background()
	host := newHost(t)
	activated, err := host.Guest.Activate(ctx, roundtrip.FullContext())
	require.NoError(t, err)
	assert.Equal(t, bindings.Result[bindings.Unit, string]{}, activated)
	migrated, err := host.Guest.Migrate(ctx, migrateFrom)
	require.NoError(t, err)
	assert.Equal(t, bindings.Result[bindings.Unit, string]{}, migrated)
	rejected, err := host.Guest.Migrate(ctx, migrateFrom+1)
	require.NoError(t, err)
	assert.True(t, rejected.Failed)
	require.NoError(t, host.Guest.Deactivate(ctx))
}

func onEventWant(id string) bindings.Result[bindings.Unit, bindings.Error] {
	failure, found := roundtrip.ErrorFor(id)
	if !found {
		return bindings.Result[bindings.Unit, bindings.Error]{}
	}
	return bindings.Result[bindings.Unit, bindings.Error]{Err: failure, Failed: true}
}

func TestRoundtripOnEventErrors(t *testing.T) {
	host := newHost(t)
	ctx := context.Background()
	for _, id := range append([]string{"ok"}, roundtrip.ErrorIDs()...) {
		t.Run(id, func(t *testing.T) {
			got, err := host.Guest.OnEvent(ctx, id, "event", `{"p":1}`, roundtrip.FullContext())
			require.NoError(t, err)
			assert.Equal(t, onEventWant(id), got)
		})
	}
}

func TestRoundtripActionFollowUps(t *testing.T) {
	host := newHost(t)
	ctx := context.Background()
	for _, id := range roundtrip.ActionIDs() {
		t.Run(id, func(t *testing.T) {
			got, err := host.Guest.Action(ctx, id, roundtrip.FullContext(), `{"v":1}`)
			require.NoError(t, err)
			assert.Equal(t, bindings.Result[bindings.ActionResult, bindings.Error]{Ok: roundtrip.ActionResultFor(id)}, got)
		})
	}
	missing, err := host.Guest.Action(ctx, "missing", roundtrip.FullContext(), `{"v":1}`)
	require.NoError(t, err)
	assert.Equal(t, bindings.Result[bindings.ActionResult, bindings.Error]{
		Err:    bindings.ErrorNotFound{Value: "missing"},
		Failed: true,
	}, missing)
}

func TestRoundtripMcpCall(t *testing.T) {
	host := newHost(t)
	ctx := context.Background()
	for _, name := range []string{"done", "pending"} {
		t.Run(name, func(t *testing.T) {
			got, err := host.Guest.McpCall(ctx, name, `{"a":1}`, roundtrip.FullContext())
			require.NoError(t, err)
			assert.Equal(t, bindings.Result[bindings.ToolOutcome, bindings.Error]{Ok: roundtrip.ToolOutcomeFor(name)}, got)
		})
	}
	denied, err := host.Guest.McpCall(ctx, "denied-needs-approval", `{"a":1}`, roundtrip.FullContext())
	require.NoError(t, err)
	failure, _ := roundtrip.ErrorFor("denied-needs-approval")
	assert.Equal(t, bindings.Result[bindings.ToolOutcome, bindings.Error]{Err: failure, Failed: true}, denied)
}

func TestRoundtripTrapReturnsAsErrorAndEngineStaysUp(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	defer func() { _ = engine.Close(ctx) }()
	trapped, err := roundtrip.Load(ctx, engine, guestWasm)
	require.NoError(t, err)
	defer func() { _ = trapped.Close(ctx) }()
	_, err = trapped.Guest.Serve(ctx, serveIface, trapName, serveArgs, roundtrip.FullContext())
	require.Error(t, err)
	fresh, err := roundtrip.Load(ctx, engine, guestWasm)
	require.NoError(t, err)
	defer func() { _ = fresh.Close(ctx) }()
	result, err := fresh.Guest.Serve(ctx, serveIface, "spaces", serveArgs, roundtrip.FullContext())
	require.NoError(t, err)
	assert.Equal(t, bindings.Result[string, bindings.Error]{Ok: serveDone}, result)
}

func ptrString(value string) *string {
	return &value
}
