package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestPostStoresTheAgentsFindingOnTheWorktree(t *testing.T) {
	built := outlineRig(tool.FileOutline{Path: "a.go", Hunks: []tool.Hunk{{NewStart: 1, NewLines: 5}}})
	built.threads.stored = tool.Thread{ID: "t7", FilePath: "a.go", StartLine: 2, EndLine: 3, Side: tool.SideRight}
	got := built.text(t, tool.NamePost, `{"filePath":"a.go","startLine":2,"endLine":3,"side":"right","body":"nit","idempotencyKey":"k1"}`)
	equal(t, "Posted review comment t7 on a.go:2-3 (right side).", got)
	equal(t, "worktree", built.threads.owner)
	equal(t, "worktree", built.scopes.owner)
	equal(t, []tool.Posting{{
		Comment:   tool.Comment{Author: "claude", ProviderID: "claude", ChatID: "chat-1", Body: "nit"},
		FilePath:  "a.go",
		StartLine: 2,
		EndLine:   3,
		Side:      tool.SideRight,
	}}, built.threads.posted)
}

func TestPostFailures(t *testing.T) {
	t.Run("scope unavailable", func(t *testing.T) {
		built := outlineRig()
		built.scopes.err = errPort
		failure := built.failure(t, tool.NamePost, postArgsFor("a.go", 1, 1, "right", "b"))
		equal(t, problem.KindFailed, failure.Kind)
		contains(t, failure.Message, "agenttools: post_review_comment: outline: port down")
	})
	t.Run("write refused", func(t *testing.T) {
		built := outlineRig(tool.FileOutline{Path: "a.go", Hunks: []tool.Hunk{{NewStart: 1, NewLines: 5}}})
		built.threads.writeErr = errPort
		failure := built.failure(t, tool.NamePost, postArgsFor("a.go", 1, 1, "right", "b"))
		equal(t, problem.KindFailed, failure.Kind)
		contains(t, failure.Message, "agenttools: post_review_comment: port down")
	})
}
