package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const suggestionsYAML = `
events:
  permission:
    ask: Perm
    map: { tool_name: tool }
    tool_suggestions:
      Bash:
        - { allow_once: {} }
        - { allow_always: { pattern: ls } }
  offered:
    api:
      ask: Offer
      map: { suggestions: offers }
    hooks:
      ask: Offer
      map: { suggestions: hook_offers }
`

func TestDescriptor_EventSuggestions(t *testing.T) {
	descriptor := decodeDescriptor(t, suggestionsYAML)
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
			assert.Len(t, descriptor.EventSuggestions(testCase.event, testCase.decoded), testCase.wantCount)
		})
	}
}
