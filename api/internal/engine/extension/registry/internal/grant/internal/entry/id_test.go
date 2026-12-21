package entry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

const (
	gitID       = domainextension.ID("git")
	workflowsID = domainextension.ID("workflows")
)

func TestID(t *testing.T) {
	tests := []struct {
		name       string
		item       entry.Grant
		id         string
		capability capability.Permission
	}{
		{name: "flag", item: entry.Grant{Extension: gitID, Capability: capability.MCP}, id: "git:mcp", capability: capability.MCP},
		{name: "process", item: entry.Grant{Extension: gitID, Capability: capability.Process("git")}, id: "git:process:git", capability: capability.Process("git")},
		{
			name:       "interface with slash",
			item:       entry.Grant{Extension: workflowsID, Capability: capability.Use("crowbar:forge/hosting")},
			id:         "workflows:use:crowbar:forge/hosting",
			capability: capability.Use("crowbar:forge/hosting"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.id, tt.item.ID())

			extension, capability, err := entry.ParseID(tt.id)

			require.NoError(t, err)
			require.Equal(t, tt.item.Extension, extension)
			require.Equal(t, tt.capability, capability)
		})
	}
}

func TestParseIDRefusals(t *testing.T) {
	for _, id := range []string{"", "git", "git:", ":mcp", "Git:mcp"} {
		t.Run(id, func(t *testing.T) {
			_, _, err := entry.ParseID(id)

			require.ErrorIs(t, err, entry.ErrUnknown)
			require.ErrorContains(t, err, id)
		})
	}
}
