package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestCrash(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, r *rig)
		after func(t *testing.T, r *rig, err error)
	}{
		{"a crash is counted and the extension keeps serving", func(t *testing.T, r *rig) {
			t.Helper()
			r.turnOn(t)
		}, func(t *testing.T, r *rig, err error) {
			t.Helper()
			require.NoError(t, err)
			status, statusErr := r.ext.Status(demoID)
			require.NoError(t, statusErr)
			require.Equal(t, uint64(1), status.Crashes)
			require.True(t, r.ext.On(demoID))
			require.NoError(t, r.callTimes(t, 1))
		}},
		{"repeated crashes never leave it crashed", func(t *testing.T, r *rig) {
			t.Helper()
			r.turnOn(t)
			for range model.CrashLimit {
				require.NoError(t, r.ext.Crash(t.Context(), demoID))
			}
		}, func(t *testing.T, r *rig, err error) {
			t.Helper()
			require.NoError(t, err)
			require.True(t, r.ext.On(demoID))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.setup(t, r)
			tt.after(t, r, r.ext.Crash(t.Context(), demoID))
		})
	}
}
