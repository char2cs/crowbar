package diff_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

type numstatCase struct {
	name    string
	numstat string
	want    []diff.Summary
}

func (tc numstatCase) run(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		rangeNameStatusKey: {Stdout: nul("M", "a.txt", "M", "b.txt")},
		rangeNumstatKey:    {Stdout: tc.numstat},
	})
	got, err := diff.New(git).RangeFiles("/repo", "base..HEAD")
	if err != nil {
		t.Fatalf("range files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestRangeFilesParsesNumstat(t *testing.T) {
	cases := []numstatCase{
		{
			name:    "plain counts",
			numstat: nul("3\t1\ta.txt", "0\t4\tb.txt"),
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusModified, Additions: 3, Deletions: 1},
				{Path: "b.txt", Status: diff.StatusModified, Deletions: 4},
			},
		},
		{
			name:    "binary counts as minus one",
			numstat: nul("-\t-\ta.txt"),
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusModified, Additions: -1, Deletions: -1},
				{Path: "b.txt", Status: diff.StatusModified},
			},
		},
		{
			name:    "renames carry both paths after the counts",
			numstat: "5\t2\t\x00a.txt\x00b.txt\x00",
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusModified},
				{Path: "b.txt", Status: diff.StatusModified, Additions: 5, Deletions: 2},
			},
		},
		{
			name:    "unreadable entries count nothing",
			numstat: nul("x\ty\ta.txt", "garbage", "7\t7\t"),
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusModified},
				{Path: "b.txt", Status: diff.StatusModified},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
