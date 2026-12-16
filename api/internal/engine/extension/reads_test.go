package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReads(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"the catalogue lists no interface when nothing is provided", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.Empty(t, r.ext.Catalogue().Interfaces)
		}},
		{"an extension providing no interface is on while enabled and off once disabled", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.False(t, r.ext.On(demoID))
			r.turnOn(t)
			require.True(t, r.ext.On(demoID))

			require.NoError(t, r.ext.Disable(ctx, demoID))

			require.False(t, r.ext.On(demoID))
		}},
		{"an extension without tools lists none", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.Empty(t, r.ext.Tools(demoID))
		}},
		{"a space without decorations has an empty snapshot", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			snapshot, err := r.ext.Decorations(ctx, spaceOne)

			require.NoError(t, err)
			require.Empty(t, snapshot.Entries)
		}},
		{"a folder without constraints has no rules", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			rules, err := r.ext.Constraints(ctx, demoID, "folder-1")

			require.NoError(t, err)
			require.Empty(t, rules)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}
