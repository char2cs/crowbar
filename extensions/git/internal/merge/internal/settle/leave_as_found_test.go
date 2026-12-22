package settle_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
)

func dirtyFailure() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "error: Your local changes would be overwritten"}
}

func TestMergeLeavesTheWorktreeAsFound(t *testing.T) {
	cases := []Case{
		{
			Name:      "a failed merge that left MERGE_HEAD is aborted",
			Script:    Script{Merge: Boom(), Marker: "MERGE_HEAD"},
			WantMsg:   "boom",
			WantCalls: []string{"merge --abort"},
		},
		{
			Name:    "an abort that fails is reported with the failure",
			Script:  Script{Merge: Boom(), Marker: "MERGE_HEAD", Abort: CannotAbort()},
			WantMsg: "restoring the worktree",
		},
		{
			Name:    "a failure that started nothing is left alone",
			Script:  Script{Merge: Boom()},
			WantMsg: "boom",
		},
		{
			Name:      "a classified failure keeps its sentinel after the abort",
			Script:    Script{Merge: dirtyFailure(), Marker: "MERGE_HEAD"},
			WantErr:   fault.ErrDirtyTree,
			WantCalls: []string{"merge --abort"},
		},
		{
			Name:      "unmerged paths are a conflict, aborted and reported pending",
			Script:    Script{Merge: Boom(), Marker: "MERGE_HEAD", Unmerged: true},
			WantPend:  true,
			WantCalls: []string{"merge --abort"},
		},
		{
			Name:    "an index that cannot be read is reported",
			Script:  Script{Merge: Boom(), Marker: "MERGE_HEAD", Failures: map[string]error{"ls-files --unmerged": errors.New("process gone")}},
			WantMsg: "reading the index",
		},
		{
			Name:    "a failure to start the process is reported",
			Script:  Script{Failures: map[string]error{MergeCmd: errors.New("process gone")}},
			WantMsg: "process gone",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) { tc.Run(t) })
	}
}
