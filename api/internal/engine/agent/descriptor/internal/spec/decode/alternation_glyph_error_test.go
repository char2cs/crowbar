package decode_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

func TestAlternationGlyphError_Error(t *testing.T) {
	testCases := []struct {
		name         string
		err          *decode.AlternationGlyphError
		wantContains string
	}{
		{"named event", &decode.AlternationGlyphError{Event: "tool_pre", Field: "tool_name", Value: "a || b"}, `event "tool_pre" field "tool_name": "a || b"`},
		{"unnamed event", &decode.AlternationGlyphError{Field: "tool_name", Value: "a || b"}, `event "<unknown>" field "tool_name"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Contains(t, testCase.err.Error(), testCase.wantContains)
		})
	}
}
