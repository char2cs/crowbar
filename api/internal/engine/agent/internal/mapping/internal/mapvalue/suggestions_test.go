package mapvalue_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func suggestionsDescriptor() *descriptor.Descriptor {
	return &descriptor.Descriptor{Events: descriptor.EventTable{
		"permission": {
			Map: descriptor.FieldMap{"tool_name": descriptor.Paths("tool")},
			ToolSuggestions: map[string][]map[string]any{
				"Bash": {{"allow_once": map[string]any{}}, {"allow_always": map[string]any{"pattern": "ls"}}},
			},
		},
		"offered": {
			API:   &descriptor.ChannelBlock{Map: descriptor.FieldMap{"suggestions": descriptor.Paths("offers")}},
			Hooks: &descriptor.ChannelBlock{Map: descriptor.FieldMap{"suggestions": descriptor.Paths("hook_offers")}},
		},
	}}
}

func TestEventSuggestions(t *testing.T) {
	testCases := []struct {
		name      string
		event     string
		decoded   map[string]any
		wantCount int
	}{
		{"declared per tool", "permission", map[string]any{"tool": "Bash"}, 2},
		{"tool without declared suggestions", "permission", map[string]any{"tool": "Edit"}, 0},
		{"offered by the provider payload", "offered", map[string]any{"offers": []any{"a", "b", "c"}}, 3},
		{"offered through a channel block", "offered", map[string]any{"hook_offers": []any{"x"}}, 1},
		{"undeclared event", "absent", map[string]any{}, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := mapvalue.EventSuggestions(suggestionsDescriptor(), testCase.event, testCase.decoded)

			assert.Len(t, got, testCase.wantCount)
		})
	}
}
