package merge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

func boom() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "fatal: boom"}
}

func dirtyFailure() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "error: Your local changes would be overwritten"}
}

func cannotAbort() cli.Result {
	return cli.Result{ExitCode: 128, Stderr: "cannot abort"}
}

func TestMergeLeavesTheWorktreeAsFound(t *testing.T) {
	cases := []scriptCase{
		{
			name:      "a failed merge that left MERGE_HEAD is aborted",
			script:    script{merge: boom(), marker: "MERGE_HEAD"},
			wantMsg:   "boom",
			wantCalls: []string{"merge --abort"},
		},
		{
			name:    "an abort that fails is reported with the failure",
			script:  script{merge: boom(), marker: "MERGE_HEAD", abort: cannotAbort()},
			wantMsg: "restoring the worktree",
		},
		{
			name:    "a failure that started nothing is left alone",
			script:  script{merge: boom()},
			wantMsg: "boom",
		},
		{
			name:      "a classified failure keeps its sentinel after the abort",
			script:    script{merge: dirtyFailure(), marker: "MERGE_HEAD"},
			wantErr:   merge.ErrDirtyTree,
			wantCalls: []string{"merge --abort"},
		},
		{
			name:      "unmerged paths are a conflict, aborted and reported pending",
			script:    script{merge: boom(), marker: "MERGE_HEAD", unmerged: true},
			wantPend:  true,
			wantCalls: []string{"merge --abort"},
		},
		{
			name:    "an index that cannot be read is reported",
			script:  script{merge: boom(), marker: "MERGE_HEAD", failures: map[string]error{"ls-files --unmerged": errors.New("process gone")}},
			wantMsg: "reading the index",
		},
		{
			name:    "a failure to start the process is reported",
			script:  script{failures: map[string]error{mergeCmd: errors.New("process gone")}},
			wantMsg: "process gone",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
