package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

const timedOut = "No new review comments arrived. Call wait_for_review_comments again to keep watching."

func TestWaitParksWhenNothingNeedsAttention(t *testing.T) {
	tests := []struct {
		name string
		args string
		want uint64
	}{
		{"default", `{}`, 50000},
		{"explicit", `{"timeoutSeconds":7}`, 7000},
		{"clamped high", `{"timeoutSeconds":500}`, 100000},
		{"clamped low", `{"timeoutSeconds":-5}`, 1000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			outcome, err := built.call(tool.NameWaitComments, tc.args)
			equal(t, nil, err)
			equal(t, "git/w-1", outcome.WaitID)
			equal(t, "", outcome.Result.Text)
			equal(t, []pendingCall{{timeoutMS: tc.want, onTimeout: answer.ToolResult{Text: timedOut}, topic: "worktree"}}, built.pending.calls)
			equal(t, 0, len(built.threads.posted)+len(built.threads.replied)+len(built.threads.resolved))
		})
	}
}

func TestWaitAnswersAtOnceWithThreadsAwaitingTheAgent(t *testing.T) {
	built := newRig()
	built.threads.threads = []tool.Thread{
		{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 2, Side: tool.SideRight, Messages: []tool.Message{{Body: "why"}}},
		{ID: "t2", FilePath: "a.go", StartLine: 3, EndLine: 3, Side: tool.SideRight, Messages: []tool.Message{{Body: "q"}, {Author: "claude", IsAgent: true, Body: "a"}}},
		{ID: "t3", Messages: []tool.Message{{Author: "ada", Body: "all"}, {Body: "more"}}},
	}
	want := "2 review threads need your attention. Reply to or resolve each one.\n" +
		header + "t1  a.go:1-2  right  unresolved  1\n    user: why\n" +
		header + "t3  general comment  -  unresolved  2\n    ada: all\n    user: more\n"
	equal(t, want, built.text(t, tool.NameWaitComments, `{}`))
	equal(t, 0, len(built.pending.calls))
}

func TestWaitFailures(t *testing.T) {
	t.Run("store failure", func(t *testing.T) {
		built := newRig()
		built.threads.listErr = errPort
		contains(t, built.failure(t, tool.NameWaitComments, `{}`).Message, "agenttools: wait_for_review_comments: port down")
	})
	t.Run("park failure", func(t *testing.T) {
		built := newRig()
		built.pending.err = errPort
		failure := built.failure(t, tool.NameWaitComments, `{}`)
		equal(t, problem.KindFailed, failure.Kind)
		contains(t, failure.Message, "agenttools: wait_for_review_comments: port down")
	})
}
