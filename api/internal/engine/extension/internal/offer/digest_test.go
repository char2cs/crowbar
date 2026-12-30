package offer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type reviewed struct {
	offered registry.Offer
	ask     registry.Ask
	version string
}

func TestDigest(
	t *testing.T,
) {
	tests := []struct {
		name   string
		change func(release *reviewed)
		same   bool
	}{
		{name: "the same release", change: func(*reviewed) {}, same: true},
		{name: "another version", change: func(release *reviewed) { release.version = "2.0.0" }},
		{name: "it asks for more", change: func(release *reviewed) { release.ask.Capabilities = []registry.Capability{"mcp"} }},
		{name: "it adds more", change: func(release *reviewed) { release.offered.Entry.Contributions.Decorations = []string{"chip"} }},
		{name: "another name is nothing it asks for or adds", change: func(release *reviewed) { release.offered.Entry.Name = "Other" }, same: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(
			t *testing.T,
		) {
			base := reviewed{version: "1.0.0"}
			changed := base
			tt.change(&changed)

			first, err := offer.Digest(base.offered, base.ask, base.version)
			require.NoError(t, err)
			second, err := offer.Digest(changed.offered, changed.ask, changed.version)
			require.NoError(t, err)

			assert.Len(t, first, 16)
			assert.Equal(t, tt.same, first == second)
		})
	}
}
