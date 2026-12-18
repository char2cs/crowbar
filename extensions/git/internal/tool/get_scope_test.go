package tool_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

const legend = "Changed line ranges follow each file, indented: right is this branch, " +
	"left the base revision, both ends inclusive. post_review_comment needs its whole anchor " +
	"inside ONE range, on the side it names.\n"

func changedFiles(count int) (
	scope tool.Scope,
) {
	scope = tool.Scope{Base: "origin/main"}
	for index := range count {
		path := fmt.Sprintf("f%03d.go", index)
		scope.Files = append(scope.Files, tool.ScopeFile{Path: path, Status: "M", Additions: 1, Deletions: 1})
		scope.Outline = append(scope.Outline, tool.FileOutline{
			Path:  path,
			Hunks: []tool.Hunk{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}},
		})
	}
	return scope
}

func TestScopeListsFilesWithTheirRanges(t *testing.T) {
	built := newRig()
	built.scopes.scope = tool.Scope{
		Base: "origin/main",
		Files: []tool.ScopeFile{
			{Path: "a.go", Status: "M", Additions: 3, Deletions: 1},
			{Path: "new.go", OldPath: "old.go", Status: "R", Additions: 2},
			{Path: "logo.png", Status: "A"},
		},
		Outline: []tool.FileOutline{
			{Path: "a.go", Hunks: []tool.Hunk{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 3}}},
			{Path: "new.go", OldPath: "old.go", Hunks: []tool.Hunk{{NewStart: 5, NewLines: 2}}, IsPartial: true},
		},
	}
	want := "Showing all 3 changed files.\n" +
		"This review covers everything on this branch since origin/main.\n" + legend +
		"status  +adds  -dels  path\n" +
		"M  +3  -1  a.go\n    right 1-3  left 1-2\n" +
		"R  +2  -0  new.go\n    right 5-6  (this file has more hunks than the review's outline collected; ranges past the last one are unknown)\n" +
		"A  +0  -0  logo.png\n    (no changed lines in this diff — this file cannot carry an anchored comment)\n"
	equal(t, want, built.text(t, tool.NameScope, `{}`))
}

func TestScopeWindowsAndRangeBudget(t *testing.T) {
	tests := []struct {
		name  string
		scope tool.Scope
		args  string
		want  string
	}{
		{"no files", tool.Scope{Base: "b"}, `{}`, "This review covers everything on this branch since b.\nNo changed files.\n"},
		{
			"offset past the end",
			changedFiles(2), `{"offset":7}`,
			"No changed files at that offset; there are 2 in total. Call get_review_scope with offset below 2.\nThis review covers everything on this branch since origin/main.\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.scopes.scope = tc.scope
			equal(t, tc.want, built.text(t, tool.NameScope, tc.args))
		})
	}
}

func TestScopeFailure(t *testing.T) {
	built := newRig()
	built.scopes.err = errPort
	failure := built.failure(t, tool.NameScope, `{}`)
	equal(t, problem.KindFailed, failure.Kind)
	contains(t, failure.Message, "agenttools: get_review_scope: port down")
}
