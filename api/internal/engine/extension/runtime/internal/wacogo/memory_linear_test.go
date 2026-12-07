package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
)

func growModule() (module []byte) {
	return []byte{
		0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
		0x01, 0x06, 0x01, 0x60, 0x01, 0x7f, 0x01, 0x7f,
		0x03, 0x02, 0x01, 0x00,
		0x05, 0x04, 0x01, 0x01, 0x01, 0x64,
		0x07, 0x08, 0x01, 0x04, 'g', 'r', 'o', 'w', 0x00, 0x00,
		0x0a, 0x08, 0x01, 0x06, 0x00, 0x20, 0x00, 0x40, 0x00, 0x0b,
	}
}

const failedGrowth = uint64(0xffffffff)

func growingModule(
	ctx context.Context,
	t *testing.T,
) (
	module api.Module,
) {
	t.Helper()
	runtime := wazero.NewRuntime(ctx)
	t.Cleanup(func() { require.NoError(t, runtime.Close(ctx)) })
	module, err := runtime.Instantiate(ctx, growModule())
	require.NoError(t, err)
	return module
}

func growBy(
	ctx context.Context,
	t *testing.T,
	module api.Module,
	pages []uint64,
) (
	results []uint64,
) {
	t.Helper()
	for _, count := range pages {
		returned, err := module.ExportedFunction("grow").Call(ctx, count)
		require.NoError(t, err)
		results = append(results, returned[0])
	}
	return results
}

func TestMemoryLinearBacksAWazeroGuest(t *testing.T) {
	tests := []struct {
		name          string
		budgetLimit   uint64
		instanceLimit uint64
		pages         []uint64
		results       []uint64
	}{
		{
			name:          "growth within both limits",
			budgetLimit:   8 * mebibyte,
			instanceLimit: 4 * mebibyte,
			pages:         []uint64{2, 3},
			results:       []uint64{1, 3},
		},
		{
			name:          "growth past the instance cap fails",
			budgetLimit:   8 * mebibyte,
			instanceLimit: 2 * mebibyte,
			pages:         []uint64{31, 1},
			results:       []uint64{1, failedGrowth},
		},
		{
			name:          "growth past the global budget fails",
			budgetLimit:   2 * mebibyte,
			instanceLimit: 64 * mebibyte,
			pages:         []uint64{31, 1},
			results:       []uint64{1, failedGrowth},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, account := admitted(t, tt.budgetLimit, tt.instanceLimit)
			ctx := experimental.WithMemoryAllocator(context.Background(), account)
			module := growingModule(ctx, t)
			require.Equal(t, tt.results, growBy(ctx, t, module, tt.pages))
			require.Equal(t, uint64(module.Memory().Size()), account.Used())
		})
	}
}
