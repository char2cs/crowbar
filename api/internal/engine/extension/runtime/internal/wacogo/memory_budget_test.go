package wacogo

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func admitAll(
	t *testing.T,
	budget *MemoryBudget,
	count int,
) {
	t.Helper()
	for range count {
		_, err := budget.Admit(DefaultInstanceMemory)
		require.NoError(t, err)
	}
}

func TestMemoryBudgetAdmit(t *testing.T) {
	tests := []struct {
		name     string
		budget   uint64
		admitted int
	}{
		{name: "eight mebibytes admits four", budget: 8 * mebibyte, admitted: 4},
		{name: "exact fit admits one", budget: admissionReserve, admitted: 1},
		{name: "below the reserve admits none", budget: admissionReserve - 1, admitted: 0},
		{name: "global budget", budget: GlobalMemoryBudget, admitted: int(GlobalMemoryBudget / admissionReserve)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := NewMemoryBudget(tt.budget)
			admitAll(t, budget, tt.admitted)
			_, err := budget.Admit(DefaultInstanceMemory)
			require.ErrorIs(t, err, ErrMemoryUnavailable)
			require.Equal(t, problem.Unavailable, problem.CodeOf(err))
			require.Equal(t, MemoryStats{
				Limit:     tt.budget,
				Used:      uint64(tt.admitted) * admissionReserve,
				Instances: tt.admitted,
			}, budget.Stats())
		})
	}
}

func TestMemoryBudgetClosingFreesRoom(t *testing.T) {
	budget := NewMemoryBudget(admissionReserve)
	first, err := budget.Admit(DefaultInstanceMemory)
	require.NoError(t, err)
	_, err = budget.Admit(DefaultInstanceMemory)
	require.ErrorIs(t, err, ErrMemoryUnavailable)
	first.Close()
	first.Close()
	require.Equal(t, MemoryStats{Limit: admissionReserve}, budget.Stats())
	_, err = budget.Admit(DefaultInstanceMemory)
	require.NoError(t, err)
}
