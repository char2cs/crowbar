package work

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCall_HidesWhatTheTranscriptDoesNotDrawAsAStep(t *testing.T) {
	cases := map[string]struct {
		call call
		want bool
	}{
		"a command":                    {call{Kind: "execute"}, false},
		"a tool of another server":     {call{Name: "mcp__docs__find"}, false},
		"a tool of its own server":     {call{Name: "mcp__crw__rename"}, true},
		"a tool of the editor":         {call{MCPServer: "editor_crw_files"}, true},
		"a tool named by its server":   {call{MCPServer: "crowbar"}, true},
		"a server that starts like it": {call{MCPServer: "crwx"}, false},
		"a plan":                       {call{Kind: "plan"}, true},
		"bookkeeping":                  {call{Kind: "meta"}, true},
		"a word to a helper":           {call{AddressesScope: "s1"}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.call.hidden())
		})
	}
}
