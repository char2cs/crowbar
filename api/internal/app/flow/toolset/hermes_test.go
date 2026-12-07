package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
)

func TestHermes_Limit(t *testing.T) {
	tests := []struct {
		name       string
		providerID string
		extensions int
		want       int
	}{
		{name: "hermes at the cap", providerID: "hermes", extensions: 15, want: 16},
		{name: "hermes over the cap", providerID: "hermes", extensions: 40, want: 16},
		{name: "codex uncapped", providerID: "codex", extensions: 40, want: 41},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lister := toolset.New(fakeRegistry{extensions: numbered(tc.extensions)}, fakeSwitch{on: true})

			names, err := lister.Names(t.Context(), "runner-1", tc.providerID)

			require.NoError(t, err)
			assert.Len(t, names, tc.want)
		})
	}
}
