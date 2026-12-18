package runner_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/settlefix"
)

func TestAbortPicksTheCommandForTheOperationInProgress(t *testing.T) {
	cases := []rootfix.ScriptCase{
		{
			Name:      "rebase",
			Script:    rootfix.Script{Merge: settlefix.Boom(), Marker: "rebase-merge"},
			WantMsg:   "boom",
			WantCalls: []string{"rebase --abort"},
		},
		{
			Name:      "apply-style rebase",
			Script:    rootfix.Script{Merge: settlefix.Boom(), Marker: "rebase-apply"},
			WantMsg:   "boom",
			WantCalls: []string{"rebase --abort"},
		},
		{
			Name:      "squash",
			Script:    rootfix.Script{Merge: settlefix.Boom(), Marker: "SQUASH_HEAD"},
			WantMsg:   "boom",
			WantCalls: []string{"reset --merge"},
		},
		{
			Name:      "pending squash message",
			Script:    rootfix.Script{Merge: settlefix.Boom(), Marker: "SQUASH_MSG", Unmerged: true},
			WantPend:  true,
			WantCalls: []string{"reset --merge"},
		},
		{
			Name:     "a conflict with nothing to abort warns and stays pending",
			Script:   rootfix.Script{Merge: settlefix.Boom(), Unmerged: true},
			WantPend: true,
			WantWarn: "no in-progress operation",
		},
		{
			Name:     "a conflict whose abort fails warns and stays pending",
			Script:   rootfix.Script{Merge: settlefix.Boom(), Marker: "MERGE_HEAD", Unmerged: true, Abort: settlefix.CannotAbort()},
			WantPend: true,
			WantWarn: "worktree may be stuck",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
