package runtime_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	tinygoFixture  = "testdata/guests/build/tinygo.wasm"
	childModeEnv   = "CROWBAR_RUNTIME_CHECK_CHILD"
	mebibyte       = 1 << 20
	checkBudget    = 8 * mebibyte
	capInstance    = 4 * mebibyte
	cpuLimit       = 500 * time.Millisecond
	testSpace      = "space-1"
	denialScope    = "fs"
	pingResult     = "ping"
	componentMagic = "\x00asm\x0d\x00\x01\x00"
	indexSuffix    = ".index"

	instancesPerRound = 4
	loweredCalls      = 1000
	loweredHintBytes  = 24 << 10
)

func TestMain(m *testing.M) {
	if os.Getenv(childModeEnv) != "" {
		os.Exit(activateOverflowing())
	}
	os.Exit(m.Run())
}

var errUnexpectedResult = errors.New("action did not return an action result")

func sharedCache() (dir string) {
	return filepath.Join(os.TempDir(), "crowbar-runtime-checks")
}

func activateOverflowing() (code int) {
	ctx := context.Background()
	engine, err := runtime.New(ctx, benchConfig(sharedCache(), memory.GlobalLimit))
	if err != nil {
		return 1
	}
	wasm, err := readFixture(benchFixture)
	if err != nil {
		return 1
	}
	module, err := engine.Compile(ctx, wasm)
	if err != nil {
		return 1
	}
	instance, err := engine.Instantiate(ctx, module, benchHost(), guest.Limits{})
	if err != nil {
		return 1
	}
	params := []witabi.Tuple2[string, string]{{F0: "mode", F1: "stack-overflow"}}
	if _, err = instance.Call(ctx, "activate", guestContext(params)); err != nil {
		return 3
	}
	return 0
}

func readFixture(path string) (
	data []byte,
	err error,
) {
	return os.ReadFile(filepath.FromSlash(path))
}

func mustRead(
	t *testing.T,
	path string,
) (
	data []byte,
) {
	t.Helper()
	data, err := readFixture(path)
	require.NoError(t, err)
	return data
}

func guestContext(
	params []witabi.Tuple2[string, string],
) (
	value wittypes.Context,
) {
	return wittypes.Context{SpaceId: testSpace, Origin: wittypes.OriginUser{}, Params: params}
}

func newEngine(
	ctx context.Context,
	t *testing.T,
	config runtime.Config,
) (
	engine *runtime.Engine,
) {
	t.Helper()
	engine, err := runtime.New(ctx, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, engine.Close(ctx)) })
	return engine
}

func defaultEngine(
	ctx context.Context,
	t *testing.T,
) (
	engine *runtime.Engine,
) {
	t.Helper()
	return newEngine(ctx, t, benchConfig(sharedCache(), memory.GlobalLimit))
}

func compileFixture(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Engine,
	path string,
) (
	module loader.Module,
) {
	t.Helper()
	module, err := engine.Compile(ctx, mustRead(t, path))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, module.Close(ctx)) })
	return module
}

func spawn(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Engine,
	module loader.Module,
	host wit.Imports,
) (
	instance guest.Instance,
) {
	t.Helper()
	instance, err := engine.Instantiate(ctx, module, host, guest.Limits{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = instance.Close(ctx) })
	return instance
}

func act(
	ctx context.Context,
	instance guest.Instance,
	id string,
	values string,
) (
	result witabi.Result[wittypes.ActionResult, wittypes.Error],
	err error,
) {
	results, err := instance.Call(ctx, "action", id, guestContext(nil), values)
	if err != nil {
		return result, err
	}
	result, isAction := results[0].(witabi.Result[wittypes.ActionResult, wittypes.Error])
	if !isAction {
		return result, errUnexpectedResult
	}
	return result, nil
}

func requirePing(
	ctx context.Context,
	t *testing.T,
	instance guest.Instance,
) {
	t.Helper()
	result, err := act(ctx, instance, "ping", "")
	require.NoError(t, err)
	require.Equal(t, pingResult, result.Ok.Value)
}

func requirePings(
	ctx context.Context,
	t *testing.T,
	instance guest.Instance,
	count int,
) {
	t.Helper()
	for range count {
		requirePing(ctx, t, instance)
	}
}

func requireCrash(
	t *testing.T,
	err error,
) {
	t.Helper()
	var trap *crash.Error
	require.ErrorAs(t, err, &trap)
}

func cacheUnderFile(t *testing.T) (dir string) {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	return filepath.Join(blocker, "cache")
}

func usableCacheDir(t *testing.T) (dir string) {
	t.Helper()
	return t.TempDir()
}

func requireOpened(
	ctx context.Context,
	t *testing.T,
	engine *runtime.Engine,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	require.NoError(t, engine.Close(ctx))
}

func requireRefused(
	_ context.Context,
	t *testing.T,
	engine *runtime.Engine,
	err error,
) {
	t.Helper()
	require.Error(t, err)
	require.Nil(t, engine)
}

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		cacheDir func(t *testing.T) string
		check    func(context.Context, *testing.T, *runtime.Engine, error)
	}{
		{name: "usable cache directory", cacheDir: usableCacheDir, check: requireOpened},
		{name: "cache directory under a file", cacheDir: cacheUnderFile, check: requireRefused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			engine, err := runtime.New(ctx, benchConfig(tt.cacheDir(t), memory.GlobalLimit))
			tt.check(ctx, t, engine, err)
		})
	}
}
