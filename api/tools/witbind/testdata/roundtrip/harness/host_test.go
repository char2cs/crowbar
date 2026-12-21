//go:build roundtrip

package harness_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

const migrateFrom = uint32(7)

func TestHostServeUnknownScenario(t *testing.T) {
	host := harness.New(t)
	assert.Equal(t,
		rtabi.Result[string, rttypes.Error]{Err: rttypes.ErrorNotFound{Value: "missing"}, Failed: true},
		harness.Serve(t, host, "missing"),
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
	host := harness.New(t)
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
	trapped, err := harness.Load(ctx, engine, harness.GuestWasm())
	require.NoError(t, err)
	defer func() { _ = trapped.Close(ctx) }()
	_, err = trapped.Guest.Serve(ctx, harness.ServeIface, harness.TrapName, harness.ServeArgs, fixture.FullContext())
	require.Error(t, err)
	fresh, err := harness.Load(ctx, engine, harness.GuestWasm())
	require.NoError(t, err)
	defer func() { _ = fresh.Close(ctx) }()
	result, err := fresh.Guest.Serve(ctx, harness.ServeIface, "spaces", harness.ServeArgs, fixture.FullContext())
	require.NoError(t, err)
	assert.Equal(t, rtabi.Result[string, rttypes.Error]{Ok: harness.ServeDone}, result)
}

func TestLoadRejectsMissingWasm(t *testing.T) {
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	defer func() { _ = engine.Close(ctx) }()
	_, err := harness.Load(ctx, engine, "missing.wasm")
	require.Error(t, err)
}
