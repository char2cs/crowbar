package provider_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

func newLevelStore() *memoryStore[domain.AgentPermissionDefault] {
	return newMemoryStore(func(p domain.AgentPermissionDefault) string { return p.ID })
}

func TestLevelGet_DefaultsToFullAuto(t *testing.T) {
	got, err := provider.NewLevel(newLevelStore()).Get(t.Context())

	require.NoError(t, err)
	require.Equal(t, "full-auto", got)
}

func TestLevelSet(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		wantCode problem.Code
		want     string
	}{
		{name: "guarded", level: "guarded", want: "guarded"},
		{name: "trusted", level: "trusted", want: "trusted"},
		{name: "full-auto", level: "full-auto", want: "full-auto"},
		{name: "unknown", level: "reckless", wantCode: problem.InvalidArgument, want: "full-auto"},
		{name: "empty", wantCode: problem.InvalidArgument, want: "full-auto"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level := provider.NewLevel(newLevelStore())

			err := level.Set(t.Context(), tt.level)

			require.Equal(t, tt.wantCode, codeOf(err))
			got, getErr := level.Get(t.Context())
			require.NoError(t, getErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLevel_StoreFailuresAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	store := newLevelStore()
	store.failing = boom
	level := provider.NewLevel(store)

	_, getErr := level.Get(t.Context())
	setErr := level.Set(t.Context(), "guarded")

	require.ErrorIs(t, getErr, boom)
	require.ErrorIs(t, setErr, boom)
}
