package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestOperationLedger(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"a started operation is failed as off when its owner goes off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			id, err := extension.StartOperation(t.Context(), r.ext, demoID)
			require.NoError(t, err)

			require.NoError(t, r.ext.Disable(t.Context(), demoID))

			require.Equal(t, "Demo is off", r.finish.reasonOf(id))
		}},
		{"an operation of another extension keeps running", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			id, err := extension.StartOperation(t.Context(), r.ext, "other")
			require.NoError(t, err)

			require.NoError(t, r.ext.Disable(t.Context(), demoID))

			require.Empty(t, r.finish.reasonOf(id))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}
