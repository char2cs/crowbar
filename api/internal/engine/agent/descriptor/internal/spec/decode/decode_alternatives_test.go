package decode_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestDecodeAlternatives_Rejects(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"any_of operator", "tool_name: { any_of: [a, b] }"},
		{"empty first_present", "tool_name: { first_present: [] }"},
		{"extra operator key", "tool_name: { first_present: [a, b], extra: c }"},
		{"non list operator value", "tool_name: { first_present: not_a_list }"},
		{"sequence value", "tool_name: [a, b]"},
		{"mapping that is no alternative", "x: { first_present: [ { unknown: y } ] }"},
		{"sequence item", "x: { first_present: [ [a] ] }"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeFieldMap(testCase.document)

			assert.Error(t, err)
		})
	}
}

func TestDecodeAlternatives_RejectsTheAlternationGlyph(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"scalar", `tool_name: "item.tool || item.type"`},
		{"within first_present", `tool_name: { first_present: ["item.tool || item.type", item.type] }`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := decodeFieldMap(testCase.document)

			var glyph *decode.AlternationGlyphError
			require.ErrorAs(t, err, &glyph)
			assert.Equal(t, "tool_name", glyph.Field)
		})
	}
}

func decodeFieldMap(document string) (
	fields wire.FieldMap,
	err error,
) {
	err = yaml.Unmarshal([]byte(document), &fields)
	return fields, err
}
