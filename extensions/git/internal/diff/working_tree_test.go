package diff_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

const (
	statusKey     = "status --porcelain=v2 -z"
	nameStatusKey = "diff --name-status -M -z base --"
	numstatKey    = "diff --numstat -M -z base --"
	statusEntry   = " N... 100644 100644 100644 aaaa bbbb "
)

func nul(records ...string) string {
	return strings.Join(records, "\x00") + "\x00"
}

type workingTreeCase struct {
	name       string
	status     cli.Result
	nameStatus string
	want       []diff.Summary
}

func (tc workingTreeCase) run(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		statusKey:     tc.status,
		nameStatusKey: {Stdout: tc.nameStatus},
		numstatKey:    {},
	})
	got, err := diff.New(git).Files("/repo", "base")
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestFilesMergeTheWorkingTree(t *testing.T) {
	cases := []workingTreeCase{
		{
			name: "staged and unstaged marks",
			status: cli.Result{Stdout: nul(
				"1 .M"+statusEntry+"a.txt",
				"1 M."+statusEntry+"b.txt",
				"1 MM"+statusEntry+"c.txt",
				"1 .."+statusEntry+"clean.txt",
			)},
			nameStatus: nul("M", "a.txt", "M", "b.txt", "M", "c.txt"),
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusModified, Uncommitted: true},
				{Path: "b.txt", Status: diff.StatusModified, Uncommitted: true, Staged: true},
				{Path: "c.txt", Status: diff.StatusModified, Uncommitted: true, Staged: true},
			},
		},
		{
			name: "renamed and unmerged entries",
			status: cli.Result{Stdout: nul(
				"2 R."+statusEntry+"R100 new name.txt", "old.txt",
				"u UU N... 100644 100644 100644 100644 aaaa bbbb cccc conflict.txt",
				"2 .R"+statusEntry+"R100 moved.txt", "was.txt",
			)},
			nameStatus: nul("R100", "old.txt", "new name.txt", "M", "conflict.txt", "R100", "was.txt", "moved.txt"),
			want: []diff.Summary{
				{Path: "new name.txt", OldPath: "old.txt", Status: diff.StatusRenamed, Uncommitted: true, Staged: true},
				{Path: "conflict.txt", Status: diff.StatusModified, Uncommitted: true},
				{Path: "moved.txt", OldPath: "was.txt", Status: diff.StatusRenamed, Uncommitted: true},
			},
		},
		{
			name:       "untracked entries are appended once",
			status:     cli.Result{Stdout: nul("? dir/", "? new file.txt", "? a.txt", "ignored line")},
			nameStatus: nul("A", "a.txt"),
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusAdded, Uncommitted: true},
				{Path: "dir/", Status: diff.StatusUntracked, Uncommitted: true},
				{Path: "new file.txt", Status: diff.StatusUntracked, Uncommitted: true},
			},
		},
		{
			name:       "malformed records are skipped",
			status:     cli.Result{Stdout: nul("1 M", "2 R. short", "u UU short", "1 X"+statusEntry+"short.txt", "1 XM"+statusEntry+"x.txt")},
			nameStatus: nul("M", "x.txt"),
			want:       []diff.Summary{{Path: "x.txt", Status: diff.StatusModified, Uncommitted: true, Staged: true}},
		},
		{
			name:       "failing status leaves the files unmerged",
			status:     cli.Result{ExitCode: 128, Stderr: "fatal"},
			nameStatus: nul("M", "a.txt"),
			want:       []diff.Summary{{Path: "a.txt", Status: diff.StatusModified}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
