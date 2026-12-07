package semtok_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

func TestFromCapabilitiesSupportsNothingWhenAbsentOrMalformed(t *testing.T) {
	for _, raw := range []string{`{}`, `not json`, ``, `{"semanticTokensProvider":null}`} {
		support := semtok.FromCapabilities(json.RawMessage(raw))
		assert.False(t, support.Full(), raw)
		assert.False(t, support.Delta(), raw)
		assert.False(t, support.Range(), raw)
	}
}

func TestFromCapabilitiesSupportsNothingWhenRemappingWithoutLegend(t *testing.T) {
	support := semtok.FromCapabilities(json.RawMessage(`{}`))
	data := remapData(t, support, []uint32{0, 0, 1, 4, 0b1})
	assert.Equal(t, []uint32{0, 0, 1, 26, 0}, data)
}
