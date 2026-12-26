package runtime_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witcalls "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/calls"
	witconstraints "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/constraints"
	witdecorations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/decorations"
	witevents "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/events"
	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	witmigration "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/migration"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"
	witsettings "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/settings"
	witspaces "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/spaces"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	witthreads "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/threads"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	benchFixture = "testdata/guests/build/rust.wasm"
	benchVersion = "bench"
	benchCPU     = 2 * time.Second
	benchWall    = 10 * time.Second

	coldActivationBudget = 150 * time.Millisecond
	coldActivationRounds = 40
	percentile95         = 95
	percentileScale      = 100
)

type systemClock struct{}

func (systemClock) Now() (
	now time.Time,
) {
	return time.Now()
}

func (systemClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer budget.Timer,
) {
	return time.AfterFunc(delay, fire)
}

func (systemClock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	return cpu.New()
}

type wallClockFake struct{}

func (wallClockFake) Now(
	context.Context,
) (
	datetime witwallclock.Datetime,
	err error,
) {
	return witwallclock.Datetime{}, nil
}

func (wallClockFake) Resolution(
	context.Context,
) (
	datetime witwallclock.Datetime,
	err error,
) {
	return witwallclock.Datetime{}, nil
}

type randomFake struct{}

func (randomFake) GetRandomBytes(
	_ context.Context,
	length uint64,
) (
	data []uint8,
	err error,
) {
	return make([]uint8, length), nil
}

func (randomFake) GetRandomU64(
	context.Context,
) (
	value uint64,
	err error,
) {
	return 0, nil
}

func benchHost() (
	host wit.Imports,
) {
	return wit.Imports{
		WallClock:   wallClockFake{},
		Random:      randomFake{},
		Calls:       struct{ witcalls.Host }{},
		Constraints: struct{ witconstraints.Host }{},
		Decorations: struct{ witdecorations.Host }{},
		Events:      struct{ witevents.Host }{},
		Folders:     struct{ witfolders.Host }{},
		Fs:          struct{ witfs.Host }{},
		Interop:     struct{ witinterop.Host }{},
		Log:         struct{ witlog.Host }{},
		Migration:   struct{ witmigration.Host }{},
		Net:         struct{ witnet.Host }{},
		Operations:  struct{ witoperations.Host }{},
		Process:     struct{ witprocess.Host }{},
		Secret:      struct{ witsecret.Host }{},
		Settings:    struct{ witsettings.Host }{},
		Spaces:      struct{ witspaces.Host }{},
		Storage:     struct{ witstorage.Host }{},
		Threads:     struct{ witthreads.Host }{},
	}
}

func benchConfig(
	cacheDir string,
	memoryBudget uint64,
) (
	config runtime.Config,
) {
	return runtime.Config{
		CacheDir:       cacheDir,
		Version:        benchVersion,
		MemoryBudget:   memoryBudget,
		InstanceMemory: memory.DefaultInstanceLimit,
		Limits:         budget.Limits{CPU: benchCPU, Wall: benchWall},
		Clock:          systemClock{},
		Log:            io.Discard,
	}
}

func benchRuntime(
	ctx context.Context,
	tb testing.TB,
	cacheDir string,
) (
	engine *runtime.Engine,
) {
	tb.Helper()
	engine, err := runtime.New(ctx, benchConfig(cacheDir, memory.GlobalLimit))
	require.NoError(tb, err)
	tb.Cleanup(func() { require.NoError(tb, engine.Close(ctx)) })
	return engine
}

func benchWasm(
	tb testing.TB,
) (
	wasm []byte,
) {
	tb.Helper()
	wasm, err := os.ReadFile(filepath.FromSlash(benchFixture))
	require.NoError(tb, err, "build the guest fixtures with go generate ./...")
	return wasm
}

func BenchmarkCompileCold(b *testing.B) {
	ctx := context.Background()
	wasm := benchWasm(b)
	for range b.N {
		b.StopTimer()
		engine := benchRuntime(ctx, b, b.TempDir())
		b.StartTimer()
		module, err := engine.Compile(ctx, wasm)
		b.StopTimer()
		require.NoError(b, err)
		require.NoError(b, module.Close(ctx))
	}
}

func BenchmarkCompileWarm(b *testing.B) {
	ctx := context.Background()
	wasm := benchWasm(b)
	engine := benchRuntime(ctx, b, b.TempDir())
	seed, err := engine.Compile(ctx, wasm)
	require.NoError(b, err)
	require.NoError(b, seed.Close(ctx))
	b.ResetTimer()
	for range b.N {
		module, err := engine.Compile(ctx, wasm)
		b.StopTimer()
		require.NoError(b, err)
		require.NoError(b, module.Close(ctx))
		b.StartTimer()
	}
}

func BenchmarkInstantiate(b *testing.B) {
	ctx := context.Background()
	engine := benchRuntime(ctx, b, b.TempDir())
	module, err := engine.Compile(ctx, benchWasm(b))
	require.NoError(b, err)
	b.Cleanup(func() { require.NoError(b, module.Close(ctx)) })
	host := benchHost()
	b.ResetTimer()
	for range b.N {
		instance, err := engine.Instantiate(ctx, module, host, guest.Limits{})
		b.StopTimer()
		require.NoError(b, err)
		require.NoError(b, instance.Close(ctx))
		b.StartTimer()
	}
}

func coldActivation(
	ctx context.Context,
	b *testing.B,
	cacheDir string,
	wasm []byte,
) (
	elapsed time.Duration,
) {
	b.Helper()
	engine := benchRuntime(ctx, b, cacheDir)
	started := time.Now()
	module, err := engine.Compile(ctx, wasm)
	require.NoError(b, err)
	instance, err := engine.Instantiate(ctx, module, benchHost(), guest.Limits{})
	require.NoError(b, err)
	_, err = instance.Call(ctx, "activate", guestContext(nil))
	elapsed = time.Since(started)
	require.NoError(b, err)
	require.NoError(b, instance.Close(ctx))
	require.NoError(b, module.Close(ctx))
	return elapsed
}

func BenchmarkColdActivation(b *testing.B) {
	ctx := context.Background()
	wasm := benchWasm(b)
	cacheDir := b.TempDir()
	seed, err := benchRuntime(ctx, b, cacheDir).Compile(ctx, wasm)
	require.NoError(b, err)
	require.NoError(b, seed.Close(ctx))
	samples := make([]time.Duration, 0, max(b.N, coldActivationRounds))
	b.ResetTimer()
	for range max(b.N, coldActivationRounds) {
		samples = append(samples, coldActivation(ctx, b, cacheDir, wasm))
	}
	b.StopTimer()
	slices.Sort(samples)
	p95 := samples[len(samples)*percentile95/percentileScale]
	b.ReportMetric(float64(p95.Milliseconds()), "p95-ms")
	require.LessOrEqual(b, p95, coldActivationBudget)
}
