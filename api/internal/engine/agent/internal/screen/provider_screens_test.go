package screen_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
)

func TestNewProviderScreens(t *testing.T) {
	registry := descriptor.New("")
	screens := screen.NewProviderScreens(func(
		ctx context.Context,
		providerID string,
	) (
		*descriptor.Descriptor,
		error,
	) {
		return registry.Get(ctx, providerID, nil)
	})
	tests := []struct {
		name     string
		provider string
		found    bool
	}{
		{"a known provider has screens", "claude", true},
		{"an unknown provider has none", "no-such-provider", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, found := screens.Screens(t.Context(), tc.provider)

			assert.Equal(t, tc.found, found)
		})
	}
}
