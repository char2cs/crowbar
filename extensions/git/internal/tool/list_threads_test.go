package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestListHidesResolvedUnlessAsked(t *testing.T) {
	threads := []tool.Thread{
		{ID: "open", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: tool.SideRight, Messages: []tool.Message{{Body: "a"}}},
		{ID: "done", FilePath: "a.go", StartLine: 2, EndLine: 2, Side: tool.SideRight, IsResolved: true, Messages: []tool.Message{{Body: "b"}}},
	}
	tests := []struct {
		name string
		args string
		want string
	}{
		{"unresolved only", `{}`, "Showing all 1 threads.\n" + header + "open  a.go:1-1  right  unresolved  1\n    user: a\n"},
		{"with resolved", `{"includeResolved":true}`, "Showing all 2 threads.\n" + header +
			"open  a.go:1-1  right  unresolved  1\n    user: a\n" +
			"done  a.go:2-2  right  resolved  1\n    user: b\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.threads.threads = threads
			equal(t, tc.want, built.text(t, tool.NameList, tc.args))
		})
	}
}

func TestListFailures(t *testing.T) {
	t.Run("unknown thread id", func(t *testing.T) {
		built := newRig()
		built.threads.threads = plainThreads(1)
		failure := built.failure(t, tool.NameList, `{"threadId":"zzz"}`)
		equal(t, problem.KindNotFound, failure.Kind)
		equal(t, "no review thread zzz", failure.Message)
	})
	t.Run("store failure", func(t *testing.T) {
		built := newRig()
		built.threads.listErr = errPort
		failure := built.failure(t, tool.NameList, `{}`)
		equal(t, problem.KindFailed, failure.Kind)
		contains(t, failure.Message, "agenttools: list_review_threads: port down")
	})
}
