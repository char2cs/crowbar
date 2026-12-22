package decode_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

func TestDecodeValues_Rejects(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"first_present operator", "item.type: { first_present: [a, b] }"},
		{"empty any_of", "item.type: { any_of: [] }"},
		{"any_of not a list", "item.type: { any_of: x }"},
		{"sequence value", "item.type: [a, b]"},
		{"extra operator key", "item.type: { any_of: [a], extra: b }"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeWhenMap(testCase.document)

			assert.Error(t, err)
		})
	}
}

func TestDecodeValues_RejectsTheAlternationGlyph(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"scalar", `item.type: "commandExecution || fileChange"`},
		{"within any_of", `item.type: { any_of: ["commandExecution || fileChange", mcpToolCall] }`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeWhenMap(testCase.document)

			var glyph *decode.AlternationGlyphError
			require.ErrorAs(t, err, &glyph)
			assert.Equal(t, "item.type", glyph.Field)
		})
	}
}
