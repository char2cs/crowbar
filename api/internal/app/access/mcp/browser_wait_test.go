package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserWait_TimeoutIsBounded(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{"over the maximum", `{"condition":"load","timeoutMs":9999999}`, `{"condition":"load","timeoutMs":30000}`},
		{"absent", `{"condition":"load"}`, `{"condition":"load","timeoutMs":10000}`},
		{"not positive", `{"condition":"load","timeoutMs":-5}`, `{"condition":"load","timeoutMs":10000}`},
		{"not a number", `{"condition":"load","timeoutMs":"soon"}`, `{"condition":"load","timeoutMs":10000}`},
		{"within bounds", `{"condition":"text","value":"hi","timeoutMs":2500}`, `{"condition":"text","timeoutMs":2500,"value":"hi"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "t1", thread: "a"}}, reply: `"ok"`}

			_, err := callBrowser(access, "browser_wait", tc.args)

			require.NoError(t, err)
			require.JSONEq(t, tc.want, access.calls[0].args)
		})
	}
}
