package status_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const (
	forkCommit    = "1111111111111111111111111111111111111111"
	originMainKey = "rev-list --count origin/main..HEAD"
	mainKey       = "rev-list --count main..HEAD"
	mergeBaseKey  = "merge-base origin/main HEAD"
	numstatKey    = "diff --numstat " + forkCommit
)

type numstatCase struct {
	name        string
	numstat     cli.Result
	wantAdded   int
	wantDeleted int
}

func (tc numstatCase) run(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		statusKey:     porcelain("# branch.head feature"),
		originMainKey: {Stdout: "2\n"},
		mergeBaseKey:  {Stdout: forkCommit + "\n"},
		numstatKey:    tc.numstat,
	}))
	snap, err := reader.Read("/repo", "main")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if snap.Added != tc.wantAdded || snap.Deleted != tc.wantDeleted {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestReadSumsNumstat(t *testing.T) {
	cases := []numstatCase{
		{name: "sums every file", numstat: cli.Result{Stdout: "3\t1\ta.txt\n4\t0\tb.txt\n"}, wantAdded: 7, wantDeleted: 1},
		{name: "binary files count nothing", numstat: cli.Result{Stdout: "-\t-\timg.png\n2\t2\tc.txt\n"}, wantAdded: 2, wantDeleted: 2},
		{name: "short lines are skipped", numstat: cli.Result{Stdout: "garbage\n\n"}},
		{name: "failing diff counts nothing", numstat: cli.Result{ExitCode: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
