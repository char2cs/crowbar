package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestOn(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		id   extension.ID
		prep func(t *testing.T, reg *registry.Registry)
		want bool
	}{
		{"an undeclared extension is off", "ghost", func(
			t *testing.T,
			reg *registry.Registry,
		) {
			t.Helper()
		}, false},
		{"a declared and enabled extension is on", "alpha", func(
			t *testing.T,
			reg *registry.Registry,
		) {
			t.Helper()
			require.NoError(t, reg.Enable(ctx, "alpha"))
		}, true},
		{"a disabled extension is off", "alpha", func(
			t *testing.T,
			reg *registry.Registry,
		) {
			t.Helper()
			require.NoError(t, reg.Enable(ctx, "alpha"))
			require.NoError(t, reg.Disable(ctx, "alpha"))
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha"))
			tt.prep(t, reg)

			require.Equal(t, tt.want, reg.On(tt.id))
		})
	}
}
