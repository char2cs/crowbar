package diff_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

const (
	rangeNameStatusKey = "diff --name-status -M -z base..HEAD --"
	rangeNumstatKey    = "diff --numstat -M -z base..HEAD --"
)

type nameStatusCase struct {
	name   string
	stdout string
	want   []diff.Summary
}

func (tc nameStatusCase) run(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		rangeNameStatusKey: {Stdout: tc.stdout},
		rangeNumstatKey:    {},
	})
	got, err := diff.New(git).RangeFiles("/repo", "base..HEAD")
	if err != nil {
		t.Fatalf("range files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestRangeFilesParsesNameStatus(t *testing.T) {
	cases := []nameStatusCase{
		{
			name:   "every status letter",
			stdout: nul("A", "a.txt", "D", "d.txt", "M", "m.txt", "T", "t.txt", "R087", "old.txt", "new.txt", "C100", "src.txt", "copy.txt"),
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusAdded},
				{Path: "d.txt", Status: diff.StatusDeleted},
				{Path: "m.txt", Status: diff.StatusModified},
				{Path: "t.txt", Status: diff.StatusModified},
				{Path: "new.txt", OldPath: "old.txt", Status: diff.StatusRenamed},
				{Path: "copy.txt", OldPath: "src.txt", Status: diff.StatusRenamed},
			},
		},
		{
			name:   "rename without both paths falls back to a plain entry",
			stdout: "R100\x00only.txt",
			want:   []diff.Summary{{Path: "only.txt", Status: diff.StatusRenamed}},
		},
		{
			name:   "code without a path",
			stdout: "D",
			want:   []diff.Summary{{Status: diff.StatusDeleted}},
		},
		{
			name:   "empty output",
			stdout: "",
			want:   []diff.Summary{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
