package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpaces(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
		want int
	}{
		{"an extension enabled while a space is open is activated for it", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.SpaceOpened(spaceOne)
		}, 1},
		{"a closed space is not activated", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.SpaceOpened(spaceOne)
			require.NoError(t, r.ext.SpaceClosed(t.Context(), spaceOne))
		}, 0},
		{"only the spaces still open are activated", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.SpaceOpened(spaceOne)
			r.ext.SpaceOpened(spaceTwo)
			require.NoError(t, r.ext.SpaceClosed(t.Context(), spaceOne))
		}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)
			tt.run(t, r)

			require.NoError(t, r.ext.Enable(t.Context(), demoID))

			require.Len(t, r.guest.called("on-event"), tt.want)
		})
	}
}
