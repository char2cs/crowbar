package wacogo

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tetratelabs/wazero/experimental"
)

func admitted(
	t *testing.T,
	budgetLimit uint64,
	instanceLimit uint64,
) (
	budget *MemoryBudget,
	account *MemoryAccount,
) {
	t.Helper()
	budget = NewMemoryBudget(budgetLimit)
	account, err := budget.Admit(instanceLimit)
	require.NoError(t, err)
	return budget, account
}

func growAll(
	memory experimental.LinearMemory,
	sizes []uint64,
) (
	grown []bool,
) {
	for _, size := range sizes {
		grown = append(grown, memory.Reallocate(size) != nil)
	}
	return grown
}

func TestMemoryAccountGrowth(t *testing.T) {
	tests := []struct {
		name          string
		budgetLimit   uint64
		instanceLimit uint64
		sizes         []uint64
		grown         []bool
		charged       uint64
	}{
		{
			name:          "within the reserve",
			budgetLimit:   8 * mebibyte,
			instanceLimit: 4 * mebibyte,
			sizes:         []uint64{mebibyte},
			grown:         []bool{true},
			charged:       admissionReserve,
		},
		{
			name:          "past the reserve charges the size",
			budgetLimit:   8 * mebibyte,
			instanceLimit: 4 * mebibyte,
			sizes:         []uint64{3 * mebibyte},
			grown:         []bool{true},
			charged:       3 * mebibyte,
		},
		{
			name:          "past the instance cap",
			budgetLimit:   8 * mebibyte,
			instanceLimit: 4 * mebibyte,
			sizes:         []uint64{4 * mebibyte, 4*mebibyte + 1},
			grown:         []bool{true, false},
			charged:       4 * mebibyte,
		},
		{
			name:          "past the global budget",
			budgetLimit:   4 * mebibyte,
			instanceLimit: 64 * mebibyte,
			sizes:         []uint64{4 * mebibyte, 5 * mebibyte},
			grown:         []bool{true, false},
			charged:       4 * mebibyte,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget, account := admitted(t, tt.budgetLimit, tt.instanceLimit)
			memory := account.Allocate(0, 64*mebibyte)
			t.Cleanup(memory.Free)
			require.Equal(t, tt.grown, growAll(memory, tt.sizes))
			require.Equal(t, tt.charged, budget.Stats().Used)
		})
	}
}

func TestMemoryAccountFreeReturnsTheMemory(t *testing.T) {
	budget, account := admitted(t, 8*mebibyte, 4*mebibyte)
	memory := account.Allocate(0, 4*mebibyte)
	buffer := memory.Reallocate(3 * mebibyte)
	require.Len(t, buffer, 3*mebibyte)
	require.Equal(t, uint64(3*mebibyte), account.Used())
	memory.Free()
	memory.Free()
	require.Zero(t, account.Used())
	require.Equal(t, admissionReserve, budget.Stats().Used)
	account.Close()
	require.Zero(t, budget.Stats().Used)
}

func TestMemoryAccountGrowthKeepsContents(t *testing.T) {
	_, account := admitted(t, 8*mebibyte, 4*mebibyte)
	memory := account.Allocate(0, 4*mebibyte)
	t.Cleanup(memory.Free)
	buffer := memory.Reallocate(65536)
	require.Equal(t, make([]byte, 65536), buffer)
	buffer[10] = 7
	grown := memory.Reallocate(2 * 65536)
	require.Len(t, grown, 2*65536)
	require.Equal(t, byte(7), grown[10])
}

func TestMemoryAccountClosedBeforeFreeKeepsTheMemoryCharged(t *testing.T) {
	budget, account := admitted(t, 8*mebibyte, 4*mebibyte)
	memory := account.Allocate(0, 4*mebibyte)
	require.NotNil(t, memory.Reallocate(3*mebibyte))
	account.Close()
	require.Equal(t, uint64(3*mebibyte), budget.Stats().Used)
	memory.Free()
	require.Zero(t, budget.Stats().Used)
}

func TestMemoryAccountKeepsAFreedBufferMappedUntilTheAccountCloses(t *testing.T) {
	defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
	_, account := admitted(t, 8*mebibyte, 4*mebibyte)
	memory := account.Allocate(0, 4*mebibyte)
	buffer := memory.Reallocate(65536)

	memory.Free()

	require.NotPanics(t, func() { buffer[0] = 1 })
	account.Close()
}

func TestMemoryAccountUnmapsAFreedBufferWhenTheAccountIsAlreadyClosed(t *testing.T) {
	budget, account := admitted(t, 8*mebibyte, 4*mebibyte)
	memory := account.Allocate(0, 4*mebibyte)
	require.NotNil(t, memory.Reallocate(65536))
	account.Close()

	memory.Free()

	require.Zero(t, budget.Stats().Used)
	require.Zero(t, budget.Stats().Unmaps)
}
