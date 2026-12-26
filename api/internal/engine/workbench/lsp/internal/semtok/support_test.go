package semtok_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

func TestSupportReadsTheProviderOptionShapes(t *testing.T) {
	cases := []struct {
		name             string
		provider         string
		full, delta, rng bool
	}{
		{"bools", `{"legend":{"tokenTypes":[]},"full":true,"range":true}`, true, false, true},
		{"delta object", `{"legend":{"tokenTypes":[]},"full":{"delta":true}}`, true, true, false},
		{"empty objects", `{"legend":{"tokenTypes":[]},"full":{},"range":{}}`, true, false, true},
		{"off", `{"legend":{"tokenTypes":[]},"full":false}`, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			support := semtok.FromCapabilities(json.RawMessage(`{"semanticTokensProvider":` + tc.provider + `}`))
			assert.Equal(t, tc.full, support.Full())
			assert.Equal(t, tc.delta, support.Delta())
			assert.Equal(t, tc.rng, support.Range())
		})
	}
}
