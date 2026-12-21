package tree_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
)

type statusGit struct {
	result cli.Result
	err    error
}

func (g statusGit) Run(
	string,
	...string,
) (
	cli.Result,
	error,
) {
	return g.result, g.err
}

const porcelain = "1 M. N... 100644 100644 100644 h h staged.go\x00" +
	"1 .M N... 100644 100644 100644 h h edited.go\x00" +
	"1 MM N... 100644 100644 100644 h h both.go\x00" +
	"2 R. N... 100644 100644 100644 h h R100 renamed.go\x00old.go\x00" +
	"u UU N... 1 2 3 4 h h h conflict.go\x00" +
	"? new.go\x00"

func readTree(t *testing.T) *tree.WorkingTree {
	t.Helper()
	got, err := tree.ReadWorkingTree(statusGit{result: cli.Result{Stdout: porcelain}}, "/r")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

type readWorkingTreeFailuresCase struct {
	name string
	git  statusGit
}

func (tc readWorkingTreeFailuresCase) run(t *testing.T) {
	if _, err := tree.ReadWorkingTree(tc.git, "/r"); err == nil {
		t.Fatal("ReadWorkingTree succeeded")
	}
}

func TestReadWorkingTreeFailures(t *testing.T) {
	tests := []readWorkingTreeFailuresCase{
		{name: "runner error", git: statusGit{err: errors.New("spawn")}},
		{name: "non zero exit", git: statusGit{result: cli.Result{ExitCode: 128, Stderr: "fatal"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestWorkingTreeDirtyPaths(t *testing.T) {
	got := readTree(t).Dirty()
	for _, path := range []string{"staged.go", "edited.go", "both.go", "renamed.go", "conflict.go", "new.go"} {
		if _, found := got[path]; !found {
			t.Fatalf("Dirty lacks %q: %v", path, got)
		}
	}
	if _, found := got["old.go"]; found || len(got) != 6 {
		t.Fatalf("Dirty = %v", got)
	}
}

func TestWorkingTreeHasTracked(t *testing.T) {
	untrackedOnly, err := tree.ReadWorkingTree(statusGit{result: cli.Result{Stdout: "? a\x00"}}, "/r")
	if err != nil {
		t.Fatal(err)
	}
	if !readTree(t).HasTracked() || untrackedOnly.HasTracked() {
		t.Fatal("HasTracked mismatch")
	}
}

func TestWorkingTreeMergeMarksFilesAndAppendsUntracked(t *testing.T) {
	files := []summary.Summary{{Path: "staged.go"}, {Path: "edited.go"}, {Path: "clean.go"}}
	got := readTree(t).Merge(files)
	byPath := map[string]summary.Summary{}
	for _, file := range got {
		byPath[file.Path] = file
	}
	if !byPath["staged.go"].Staged || !byPath["staged.go"].Uncommitted {
		t.Fatalf("staged.go = %+v", byPath["staged.go"])
	}
	failed := byPath["edited.go"].Staged || !byPath["edited.go"].Uncommitted || byPath["clean.go"].Uncommitted
	if failed {
		t.Fatalf("edited/clean = %+v %+v", byPath["edited.go"], byPath["clean.go"])
	}
	untracked := byPath["new.go"]
	if untracked.Status != summary.StatusUntracked || !untracked.Uncommitted {
		t.Fatalf("new.go = %+v", untracked)
	}
	paths := pathsOf(got)
	if len(paths) != 4 {
		t.Fatalf("merged paths = %v", paths)
	}
}

func pathsOf(files []summary.Summary) (paths []string) {
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	return paths
}
