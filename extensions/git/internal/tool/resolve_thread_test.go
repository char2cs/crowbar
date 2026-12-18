package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestResolveClosesTheThread(t *testing.T) {
	built := newRig()
	equal(t, "Resolved review thread t5.", built.text(t, tool.NameResolve, `{"threadId":"t5"}`))
	equal(t, []string{"t5"}, built.threads.resolved)
	equal(t, "worktree", built.threads.owner)
}

func TestResolveFailure(t *testing.T) {
	built := newRig()
	built.threads.writeErr = errPort
	failure := built.failure(t, tool.NameResolve, `{"threadId":"t5"}`)
	equal(t, problem.KindFailed, failure.Kind)
	contains(t, failure.Message, "agenttools: resolve_review_thread: port down")
}
