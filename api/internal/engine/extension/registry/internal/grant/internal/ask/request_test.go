package ask_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
)

func TestWantedIsSortedAndUnique(t *testing.T) {
	tests := []struct {
		name string
		ask  ask.Request
		want []ask.Permission
	}{
		{"none", ask.Request{}, nil},
		{"sorted", ask.Request{Capabilities: []ask.Permission{ask.Secret, ask.MCP}}, []ask.Permission{ask.MCP, ask.Secret}},
		{"repeated", ask.Request{Capabilities: []ask.Permission{ask.MCP, ask.MCP}}, []ask.Permission{ask.MCP}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.ask.Wanted())
		})
	}
}
