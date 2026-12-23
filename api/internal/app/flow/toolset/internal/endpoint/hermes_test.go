package endpoint_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/endpoint"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
)

func TestHermes_Limit(t *testing.T) {
	tests := []struct {
		name       string
		providerID string
		selected   bool
		want       bool
	}{
		{name: "hermes takes a selected server", providerID: "hermes", selected: true, want: true},
		{name: "hermes leaves an unselected server", providerID: "hermes"},
		{name: "another provider takes an unselected server", providerID: "codex", want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, endpoint.Listed(tc.providerID, tool.Server{Hermes: tc.selected}))
		})
	}
}
