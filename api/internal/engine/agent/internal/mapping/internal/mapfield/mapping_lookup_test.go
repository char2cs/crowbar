package mapfield_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
)

func TestLookupKind_FallsBackToTheShortestPrefixThatIsMapped(t *testing.T) {
	kinds := map[string]string{
		"collabAgentToolCall":            "other",
		"collabAgentToolCall/spawnAgent": "subagent",
		"collabAgentToolCall/wait":       "meta",
		"commandExecution":               "execute",
	}
	cases := []struct {
		name string
		key  string
		want string
		ok   bool
	}{
		{name: "an exact sub-key", key: "collabAgentToolCall/spawnAgent", want: "subagent", ok: true},
		{name: "another exact sub-key", key: "collabAgentToolCall/wait", want: "meta", ok: true},
		{name: "an unmapped sub-key falls back to its parent", key: "collabAgentToolCall/closeAgent", want: "other", ok: true},
		{name: "a bare mapped key", key: "commandExecution", want: "execute", ok: true},
		{name: "an unmapped key", key: "webSearch/x", ok: false},
	}
	for _, tc := range cases {
		got, ok := mapfield.LookupKind(kinds, tc.key)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: LookupKind(%q) = (%q,%v), want (%q,%v)", tc.name, tc.key, got, ok, tc.want, tc.ok)
		}
	}
}
