//go:build roundtrip

package harness

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
)

const (
	ServeIface = "roundtrip"
	ServeArgs  = "[]"
	ServeDone  = `"done"`
	TrapName   = "trap"
)

func GuestWasm() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "guest.wasm")
}

func New(t *testing.T) *Host {
	t.Helper()
	ctx := context.Background()
	engine := wacogo.NewEngine(ctx)
	t.Cleanup(func() { _ = engine.Close(ctx) })
	host, err := Load(ctx, engine, GuestWasm())
	require.NoError(t, err)
	t.Cleanup(func() { _ = host.Close(ctx) })
	return host
}

func Serve(
	t *testing.T,
	host *Host,
	scenario string,
) rtabi.Result[string, rttypes.Error] {
	t.Helper()
	result, err := host.Guest.Serve(context.Background(), ServeIface, scenario, ServeArgs, fixture.FullContext())
	require.NoError(t, err)
	return result
}

func Require(
	t *testing.T,
	scenario string,
) *Host {
	t.Helper()
	host := New(t)
	result := Serve(t, host, scenario)
	assert.Empty(t, host.Verifier.Failures())
	assert.Equal(t, rtabi.Result[string, rttypes.Error]{Ok: ServeDone}, result)
	return host
}
