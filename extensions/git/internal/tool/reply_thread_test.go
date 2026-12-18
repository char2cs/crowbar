package tool_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestReplyAddsAnAgentMessage(t *testing.T) {
	built := newRig()
	got := built.text(t, tool.NameReply, `{"threadId":"t3","body":"fixed","idempotencyKey":"k"}`)
	equal(t, "Replied to review thread t3.", got)
	equal(t, []string{"t3"}, built.threads.repliedTo)
	equal(t, []tool.Comment{{Author: "claude", ProviderID: "claude", ChatID: "chat-1", Body: "fixed"}}, built.threads.replied)
	equal(t, "worktree", built.threads.owner)
}

func TestReplyFailures(t *testing.T) {
	tests := []struct {
		name string
		args string
		err  error
		kind problem.ErrorKind
		want string
	}{
		{"blank body", `{"threadId":"t3","body":" "}`, nil, problem.KindInvalid, "agenttools: reply_to_review_thread: body must not be empty"},
		{"oversized body", `{"threadId":"t3","body":"` + strings.Repeat("a", 4001) + `"}`, nil, problem.KindInvalid, "agenttools: reply_to_review_thread: body is 4001 characters, over the 4000-character limit; shorten it and call again"},
		{"store refuses", `{"threadId":"t3","body":"ok"}`, errPort, problem.KindFailed, "agenttools: reply_to_review_thread: port down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.threads.writeErr = tc.err
			failure := built.failure(t, tool.NameReply, tc.args)
			equal(t, tc.kind, failure.Kind)
			contains(t, failure.Message, tc.want)
		})
	}
}
