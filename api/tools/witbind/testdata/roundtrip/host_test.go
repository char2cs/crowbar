//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

const (
	guestWasm   = "guest.wasm"
	serveIface  = "roundtrip"
	serveArgs   = "[]"
	serveDone   = `"done"`
	trapName    = "trap"
	migrateFrom = uint32(7)
)

func newHost(t *testing.T) *Host {
	t.Helper()
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	t.Cleanup(func() { _ = engine.Close(ctx) })
	host, err := Load(ctx, engine, guestWasm)
	require.NoError(t, err)
	t.Cleanup(func() { _ = host.Close(ctx) })
	return host
}

func serve(
	t *testing.T,
	host *Host,
	scenario string,
) rtabi.Result[string, rttypes.Error] {
	t.Helper()
	result, err := host.Guest.Serve(context.Background(), serveIface, scenario, serveArgs, FullContext())
	require.NoError(t, err)
	return result
}

func requireScenario(
	t *testing.T,
	scenario string,
) *Host {
	t.Helper()
	host := newHost(t)
	result := serve(t, host, scenario)
	assert.Empty(t, host.Verifier.Failures())
	assert.Equal(t, rtabi.Result[string, rttypes.Error]{Ok: serveDone}, result)
	return host
}

func TestHostServeUnknownScenario(t *testing.T) {
	host := newHost(t)
	assert.Equal(t,
		rtabi.Result[string, rttypes.Error]{Err: rttypes.ErrorNotFound{Value: "missing"}, Failed: true},
		serve(t, host, "missing"),
	)
}

func TestHostGuestMigrateAndDeactivate(t *testing.T) {
	tests := []struct {
		name   string
		from   uint32
		failed bool
	}{
		{name: "accepted", from: migrateFrom},
		{name: "rejected", from: migrateFrom + 1, failed: true},
	}
	ctx := context.Background()
	host := newHost(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			migrated, err := host.Guest.Migrate(ctx, tc.from)
			require.NoError(t, err)
			assert.Equal(t, tc.failed, migrated.Failed)
		})
	}
	require.NoError(t, host.Guest.Deactivate(ctx))
}

func TestHostTrapReturnsAsErrorAndEngineStaysUp(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	defer func() { _ = engine.Close(ctx) }()
	trapped, err := Load(ctx, engine, guestWasm)
	require.NoError(t, err)
	defer func() { _ = trapped.Close(ctx) }()
	_, err = trapped.Guest.Serve(ctx, serveIface, trapName, serveArgs, FullContext())
	require.Error(t, err)
	fresh, err := Load(ctx, engine, guestWasm)
	require.NoError(t, err)
	defer func() { _ = fresh.Close(ctx) }()
	result, err := fresh.Guest.Serve(ctx, serveIface, "spaces", serveArgs, FullContext())
	require.NoError(t, err)
	assert.Equal(t, rtabi.Result[string, rttypes.Error]{Ok: serveDone}, result)
}

func TestLoadRejectsMissingWasm(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	defer func() { _ = engine.Close(ctx) }()
	_, err := Load(ctx, engine, "missing.wasm")
	require.Error(t, err)
}
