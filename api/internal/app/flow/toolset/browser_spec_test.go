package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBrowserSpec_Schema(t *testing.T) {
	const tab = `"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."}`
	tests := []struct {
		tool string
		want string
	}{
		{
			tool: "browser_back",
			want: `{"type":"object","properties":{` + tab + `},"required":[],"additionalProperties":false}`,
		},
		{
			tool: "browser_screenshot",
			want: `{"type":"object","properties":{` + tab + `},"required":[],"additionalProperties":false}`,
		},
		{
			tool: "browser_click",
			want: `{"type":"object","properties":{` + tab + `,"ref":{"type":"string"}},"required":["ref"],"additionalProperties":false}`,
		},
		{
			tool: "browser_open",
			want: `{"type":"object","properties":{"url":{"type":"string","description":"http(s) URL to load."},"newTab":{"type":"boolean","description":"Open an additional tab instead of reusing one."}},"required":[],"additionalProperties":false}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.tool, func(t *testing.T) {
			assert.Equal(t, tc.want, string(coreTool(t, tc.tool).InputSchema))
		})
	}
}
