package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserResolvedItem_DetailRendering(t *testing.T) {
	const reply = `{"items":[{"found":true,"ref":"e1","matchedBy":"selector","text":"Hello","html":"<h2>Hello</h2>","styles":{"color":"red"}}]}`
	tests := []struct {
		detail string
		want   string
	}{
		{"refs", "found e1 (selector)"},
		{"text", "found e1 (selector)\n  text: Hello"},
		{"html", "found e1 (selector)\n  html: <h2>Hello</h2>"},
		{"styles", "found e1 (selector)\n  styles: {\"color\":\"red\"}"},
	}
	for _, tc := range tests {
		t.Run(tc.detail, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}}, reply: reply}

			out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "https://x.test", "element", headingItem), tc.detail))

			require.NoError(t, err)
			require.Contains(t, out, tc.want)
			require.Contains(t, access.calls[0].args, `"detail":"`+tc.detail+`"`)
		})
	}
}

func TestBrowserResolvedItem_MatchDefaultsToSelector(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}},
		reply: `{"items":[{"found":true,"ref":"e9"}]}`,
	}

	out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "https://x.test", "element", headingItem), ""))

	require.NoError(t, err)
	require.Contains(t, out, "found e9 (selector)")
}
