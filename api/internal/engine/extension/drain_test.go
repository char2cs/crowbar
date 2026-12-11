package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestDrain(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"drops the instances and lets the next call start fresh ones", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			_, err := r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
			require.NoError(t, err)
			require.Equal(t, 1, r.guest.instances())

			require.NoError(t, r.ext.Drain(t.Context(), demoID))
			_, err = r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")

			require.NoError(t, err)
			require.Equal(t, 2, r.guest.instances())
		}},
		{"is a no-op for an extension that never ran", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Drain(t.Context(), demoID))
			require.Zero(t, r.guest.instances())
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

func TestShutdown(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, r.ext.Shutdown(t.Context()))

	_, err := r.ext.Action(t.Context(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
	require.ErrorIs(t, err, model.ErrUnavailable)
}
