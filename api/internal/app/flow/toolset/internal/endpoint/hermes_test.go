package endpoint_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/endpoint"
)

func TestHermes_Limit(t *testing.T) {
	tests := []struct {
		name       string
		providerID string
		extensions int
		want       int
	}{
		{name: "hermes at the cap", providerID: "hermes", extensions: 15, want: 15},
		{name: "hermes over the cap", providerID: "hermes", extensions: 40, want: 15},
		{name: "codex uncapped", providerID: "codex", extensions: 40, want: 40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Len(t, endpoint.Limit(tc.providerID, make([]string, tc.extensions)), tc.want)
		})
	}
}
