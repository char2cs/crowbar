package browser_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserSpec_RejectsBadArguments(t *testing.T) {
	tests := []struct {
		name string
		tool string
		args string
		want string
	}{
		{"forged scope on a tabless tool", "browser_open", `{"url":"https://a.test","chatId":"chat-b"}`, "unknown argument"},
		{"tab on a tabless tool", "browser_open", `{"tab":"t1"}`, "unknown argument"},
		{"unknown argument on a tab tool", "browser_back", `{"threadId":"x"}`, "unknown argument"},
		{"missing required", "browser_click", `{}`, "ref is required"},
		{"null required", "browser_click", `{"ref":null}`, "ref is required"},
		{"empty required", "browser_navigate", `{"url":""}`, "url is required"},
		{"one of several required", "browser_type", `{"ref":"e1"}`, "text is required"},
		{"not an object", "browser_click", `[1]`, "arguments are not valid"},
		{"tab is not a string", "browser_back", `{"tab":3}`, "tab must be a string"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "t1", thread: "a"}}}

			_, err := callBrowser(access, tc.tool, tc.args)

			require.ErrorContains(t, err, tc.want)
			require.Empty(t, access.calls)
		})
	}
}
