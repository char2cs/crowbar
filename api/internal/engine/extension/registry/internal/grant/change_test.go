package grant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestChangeEmpty(t *testing.T) {
	tests := []struct {
		name   string
		change grant.Change
		empty  bool
	}{
		{name: "nothing", change: grant.Change{}, empty: true},
		{name: "grant", change: grant.Change{Grants: []grant.Capability{grant.MCP}}},
		{name: "template", change: grant.Change{Templates: []string{"git"}}},
		{name: "tool", change: grant.Change{Tools: []string{"status"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.empty, tt.change.Empty())
		})
	}
}
