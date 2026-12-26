package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestEventTable_DecodesEveryEvent(t *testing.T) {
	descriptor := decodeDescriptor(t, "events:\n  a: { in: A }\n  b: { out: B }\n")

	assert.Equal(t, wire.Ref{"A"}, descriptor.Events["a"].In)
	assert.Equal(t, wire.Ref{"B"}, descriptor.Events["b"].Out)
}

func TestEventTable_Rejects(t *testing.T) {
	testCases := []struct {
		name          string
		document      string
		wantContained string
	}{
		{"not a mapping", "events: [a, b]\n", "want a mapping"},
		{"event that does not decode", "events:\n  tool_pre: [a]\n", `event "tool_pre"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var descriptor spec.Descriptor
			err := yaml.Unmarshal([]byte(testCase.document), &descriptor)

			require.Error(t, err)
			assert.Contains(t, err.Error(), testCase.wantContained)
		})
	}
}

func TestEventTable_NamesTheEventOfAnAlternationGlyph(t *testing.T) {
	testCases := []struct {
		name     string
		document string
		field    string
	}{
		{"map", "events:\n  tool_pre:\n    in: x\n    map:\n      tool_name: \"a || b\"\n", "tool_name"},
		{"when", "events:\n  tool_pre:\n    in: x\n    when: { item.type: \"a || b\" }\n", "item.type"},
		{"wire ref", "events:\n  tool_pre:\n    ask: \"a || b\"\n", "in/ask/out"},
		{"wire ref list", "events:\n  tool_pre:\n    ask: [\"a || b\", c]\n", "in/ask/out"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var descriptor spec.Descriptor
			err := yaml.Unmarshal([]byte(testCase.document), &descriptor)

			var glyph *decode.AlternationGlyphError
			require.ErrorAs(t, err, &glyph)
			assert.Equal(t, "tool_pre", glyph.Event)
			assert.Equal(t, testCase.field, glyph.Field)
		})
	}
}
