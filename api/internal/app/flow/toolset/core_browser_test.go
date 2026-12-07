package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoreBrowser_Schemas(t *testing.T) {
	tests := []struct {
		tool string
		want string
	}{
		{
			tool: "browser_tabs",
			want: `{"type":"object","properties":{},"additionalProperties":false}`,
		},
		{
			tool: "browser_resolve",
			want: `{"type":"object","properties":{"pointer":{"type":"string","description":"The pasted pointer text, including its ⌖data line(s)."},"detail":{"type":"string","enum":["refs","text","html","styles"],"description":"What to return besides the ref; default refs."}},"required":["pointer"],"additionalProperties":false}`,
		},
		{
			tool: "browser_wait",
			want: `{"type":"object","properties":{"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."},"condition":{"type":"string","enum":["load","selector","text"]},"value":{"type":"string","description":"The selector or text; unused for load."},"timeoutMs":{"type":"integer"}},"required":["condition"],"additionalProperties":false}`,
		},
		{
			tool: "browser_type",
			want: `{"type":"object","properties":{"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."},"ref":{"type":"string"},"text":{"type":"string"},"submit":{"type":"boolean"}},"required":["ref","text"],"additionalProperties":false}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.tool, func(t *testing.T) {
			assert.JSONEq(t, tc.want, string(coreTool(t, tc.tool).InputSchema))
		})
	}
}
