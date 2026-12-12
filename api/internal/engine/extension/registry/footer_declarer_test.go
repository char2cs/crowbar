package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ agentport.FooterDeclarer = (*registry.Registry)(nil)

func TestDeclaresFooter(t *testing.T) {
	tests := []struct {
		name      string
		slots     []string
		enable    []domain.ExtensionID
		extension domain.ExtensionID
		want      bool
	}{
		{"an enabled extension declaring the slot", []string{"new-thread.footer"}, []domain.ExtensionID{"alpha"}, "alpha", true},
		{"an enabled extension without the slot", nil, []domain.ExtensionID{"alpha"}, "alpha", false},
		{"a disabled extension declaring the slot", []string{"new-thread.footer"}, nil, "alpha", false},
		{"an unknown extension", []string{"new-thread.footer"}, []domain.ExtensionID{"alpha"}, "ghost", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			given := offer("alpha")
			given.Entry.Contributions.Slots = tt.slots
			installed(ctx, t, reg, given)
			enableAll(ctx, t, reg, tt.enable)

			got, err := reg.DeclaresFooter(ctx, tt.extension)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func enableAll(
	ctx context.Context,
	t *testing.T,
	reg *registry.Registry,
	ids []domain.ExtensionID,
) {
	t.Helper()
	for _, id := range ids {
		require.NoError(t, reg.Enable(ctx, id))
	}
}
