package lookup_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
)

const claude = "claude"

func TestDescriptorLookup_ResolvesKnownProvidersAndRefusesUnknownOnes(t *testing.T) {
	descriptors := lookup.NewDescriptors(descriptor.New(t.TempDir()))

	d, err := descriptors.Get(t.Context(), claude)
	_, unknown := descriptors.Get(t.Context(), "no-such-provider")

	require.NoError(t, err)
	assert.Equal(t, claude, d.ID)
	require.Error(t, unknown)
}

func TestDescriptorLookup_AcceptsOnlyErrorFreeOverrides(t *testing.T) {
	shipped, err := os.ReadFile(filepath.Join("..", "..", "descriptor", "descriptors", claude+".yaml"))
	require.NoError(t, err)
	overridden := strings.Replace(string(shipped), "display_name: Claude", "display_name: Overridden", 1)
	tests := []struct {
		name     string
		override string
		want     string
	}{
		{name: "a clean override is accepted", override: overridden, want: "Overridden"},
		{name: "an override with validation errors is refused", override: strings.Replace(overridden, "channel: hooks, start_here: true }", "channel: bogus }", 1), want: "Claude"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			dir := filepath.Join(home, "descriptors")
			require.NoError(t, os.MkdirAll(dir, 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(dir, claude+".yaml"), []byte(tc.override), 0o600))

			d, err := lookup.NewDescriptors(descriptor.New(home)).Get(t.Context(), claude)

			require.NoError(t, err)
			assert.Equal(t, tc.want, d.DisplayName)
		})
	}
}
