package runtime_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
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
	timer wacogo.BudgetTimer,
) {
	return time.AfterFunc(delay, fire)
}

func (systemClock) ThreadCPU() (
	cpu wacogo.ThreadCPU,
	err error,
) {
	return runtime.NewThreadCPU()
}

type wallClockFake struct{}

func (wallClockFake) Now(
	context.Context,
) (
	datetime wacogo.WallClockDatetime,
	err error,
) {
	return wacogo.WallClockDatetime{}, nil
}

func (wallClockFake) Resolution(
	context.Context,
) (
	datetime wacogo.WallClockDatetime,
	err error,
) {
	return wacogo.WallClockDatetime{}, nil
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
	host runtime.Host,
) {
	return runtime.Host{
		WallClock:   wallClockFake{},
		Random:      randomFake{},
		Calls:       struct{ wacogo.Calls }{},
		Constraints: struct{ wacogo.Constraints }{},
		Decorations: struct{ wacogo.Decorations }{},
		Events:      struct{ wacogo.Events }{},
		Folders:     struct{ wacogo.Folders }{},
		Fs:          struct{ wacogo.Fs }{},
		Interop:     struct{ wacogo.Interop }{},
		Log:         struct{ wacogo.Log }{},
		Migration:   struct{ wacogo.Migration }{},
		Net:         struct{ wacogo.Net }{},
		Operations:  struct{ wacogo.Operations }{},
		Process:     struct{ wacogo.Process }{},
		Secret:      struct{ wacogo.Secret }{},
		Settings:    struct{ wacogo.Settings }{},
		Spaces:      struct{ wacogo.Spaces }{},
		Storage:     struct{ wacogo.Storage }{},
		Threads:     struct{ wacogo.Threads }{},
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
		InstanceMemory: runtime.DefaultInstanceMemory,
		Limits:         runtime.Limits{CPU: benchCPU, Wall: benchWall},
		Clock:          systemClock{},
		Log:            io.Discard,
	}
}

func benchRuntime(
	ctx context.Context,
	tb testing.TB,
	cacheDir string,
) (
	engine *runtime.Wacogo,
) {
	tb.Helper()
	engine, err := runtime.New(ctx, benchConfig(cacheDir, runtime.GlobalMemoryBudget))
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
		instance, err := engine.Instantiate(ctx, module, host)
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
	instance, err := engine.Instantiate(ctx, module, benchHost())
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
