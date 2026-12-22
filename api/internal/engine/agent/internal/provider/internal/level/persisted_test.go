package level_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/level"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func newLevelStore() *memory.Store[permission.PermissionDefault] {
	return memory.NewStore(func(p permission.PermissionDefault) string { return p.ID })
}

func TestLevelGet_DefaultsToFullAuto(t *testing.T) {
	got, err := level.New(newLevelStore()).Get(t.Context())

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
			stored := level.New(newLevelStore())

			err := stored.Set(t.Context(), tt.level)

			require.Equal(t, tt.wantCode, testutil.CodeOf(err))
			got, getErr := stored.Get(t.Context())
			require.NoError(t, getErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLevel_StoreFailuresAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	store := newLevelStore()
	store.Failing = boom
	stored := level.New(store)

	_, getErr := stored.Get(t.Context())
	setErr := stored.Set(t.Context(), "guarded")

	require.ErrorIs(t, getErr, boom)
	require.ErrorIs(t, setErr, boom)
}
