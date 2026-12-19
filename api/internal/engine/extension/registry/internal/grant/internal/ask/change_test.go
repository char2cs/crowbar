package ask_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

func TestChangeEmpty(t *testing.T) {
	tests := []struct {
		name   string
		change ask.Change
		empty  bool
	}{
		{name: "nothing", change: ask.Change{}, empty: true},
		{name: "grant", change: ask.Change{Grants: []capability.Permission{capability.MCP}}},
		{name: "template", change: ask.Change{Templates: []string{"git"}}},
		{name: "tool", change: ask.Change{Tools: []string{"status"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.empty, tt.change.Empty())
		})
	}
}
