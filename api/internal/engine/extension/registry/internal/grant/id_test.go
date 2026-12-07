package grant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestID(t *testing.T) {
	tests := []struct {
		name       string
		item       grant.Grant
		id         string
		capability grant.Capability
	}{
		{name: "flag", item: grant.Grant{Extension: gitID, Capability: grant.MCP}, id: "git:mcp", capability: grant.MCP},
		{name: "process", item: grant.Grant{Extension: gitID, Capability: grant.Process("git")}, id: "git:process:git", capability: grant.Process("git")},
		{
			name:       "interface with slash",
			item:       grant.Grant{Extension: workflowsID, Capability: grant.Use("crowbar:forge/hosting")},
			id:         "workflows:use:crowbar:forge/hosting",
			capability: grant.Use("crowbar:forge/hosting"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.id, tt.item.ID())

			extension, capability, err := grant.ParseID(tt.id)

			require.NoError(t, err)
			require.Equal(t, tt.item.Extension, extension)
			require.Equal(t, tt.capability, capability)
		})
	}
}

func TestParseIDRefusals(t *testing.T) {
	for _, id := range []string{"", "git", "git:", ":mcp", "Git:mcp"} {
		t.Run(id, func(t *testing.T) {
			_, _, err := grant.ParseID(id)

			require.ErrorIs(t, err, grant.ErrUnknown)
			require.ErrorContains(t, err, id)
		})
	}
}
