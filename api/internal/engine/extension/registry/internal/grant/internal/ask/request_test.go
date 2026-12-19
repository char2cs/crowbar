package ask_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

func TestWantedIsSortedAndUnique(t *testing.T) {
	tests := []struct {
		name string
		ask  ask.Request
		want []capability.Permission
	}{
		{"none", ask.Request{}, nil},
		{"sorted", ask.Request{Capabilities: []capability.Permission{capability.Secret, capability.MCP}}, []capability.Permission{capability.MCP, capability.Secret}},
		{"repeated", ask.Request{Capabilities: []capability.Permission{capability.MCP, capability.MCP}}, []capability.Permission{capability.MCP}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.ask.Wanted())
		})
	}
}
