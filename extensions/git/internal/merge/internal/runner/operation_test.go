package runner_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/testutil"
)

func TestAbortPicksTheCommandForTheOperationInProgress(t *testing.T) {
	cases := []testutil.ScriptCase{
		{
			Name:      "rebase",
			Script:    testutil.Script{Merge: testutil.Boom(), Marker: "rebase-merge"},
			WantMsg:   "boom",
			WantCalls: []string{"rebase --abort"},
		},
		{
			Name:      "apply-style rebase",
			Script:    testutil.Script{Merge: testutil.Boom(), Marker: "rebase-apply"},
			WantMsg:   "boom",
			WantCalls: []string{"rebase --abort"},
		},
		{
			Name:      "squash",
			Script:    testutil.Script{Merge: testutil.Boom(), Marker: "SQUASH_HEAD"},
			WantMsg:   "boom",
			WantCalls: []string{"reset --merge"},
		},
		{
			Name:      "pending squash message",
			Script:    testutil.Script{Merge: testutil.Boom(), Marker: "SQUASH_MSG", Unmerged: true},
			WantPend:  true,
			WantCalls: []string{"reset --merge"},
		},
		{
			Name:     "a conflict with nothing to abort warns and stays pending",
			Script:   testutil.Script{Merge: testutil.Boom(), Unmerged: true},
			WantPend: true,
			WantWarn: "no in-progress operation",
		},
		{
			Name:     "a conflict whose abort fails warns and stays pending",
			Script:   testutil.Script{Merge: testutil.Boom(), Marker: "MERGE_HEAD", Unmerged: true, Abort: testutil.CannotAbort()},
			WantPend: true,
			WantWarn: "worktree may be stuck",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
