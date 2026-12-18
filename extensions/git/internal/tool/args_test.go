package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestDecodeArguments(t *testing.T) {
	tests := []struct {
		name string
		tool string
		args string
		want string
	}{
		{"blank is empty object", tool.NameList, "", "No review threads."},
		{"whitespace is empty object", tool.NameList, "  \n", "No review threads."},
		{"unknown fields are ignored", tool.NameResolve, `{"threadId":"t1","idempotencyKey":"k"}`, "Resolved review thread t1."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			equal(t, tc.want, newRig().text(t, tc.tool, tc.args))
		})
	}
}

func TestDecodeRejectsMalformedArguments(t *testing.T) {
	for _, name := range []string{
		tool.NameList, tool.NameScope, tool.NamePost, tool.NameReply, tool.NameResolve, tool.NameWaitComments,
	} {
		t.Run(name, func(t *testing.T) {
			failure := newRig().failure(t, name, `{"threadId":`)
			equal(t, problem.KindInvalid, failure.Kind)
			contains(t, failure.Message, "agenttools: arguments are not valid for this tool: ")
		})
	}
}
