package runner_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

func TestAbortPicksTheCommandForTheOperationInProgress(t *testing.T) {
	cases := []mergescript.Case{
		{
			Name:      "rebase",
			Script:    mergescript.Script{Merge: mergescript.Boom(), Marker: "rebase-merge"},
			WantMsg:   "boom",
			WantCalls: []string{"rebase --abort"},
		},
		{
			Name:      "apply-style rebase",
			Script:    mergescript.Script{Merge: mergescript.Boom(), Marker: "rebase-apply"},
			WantMsg:   "boom",
			WantCalls: []string{"rebase --abort"},
		},
		{
			Name:      "squash",
			Script:    mergescript.Script{Merge: mergescript.Boom(), Marker: "SQUASH_HEAD"},
			WantMsg:   "boom",
			WantCalls: []string{"reset --merge"},
		},
		{
			Name:      "pending squash message",
			Script:    mergescript.Script{Merge: mergescript.Boom(), Marker: "SQUASH_MSG", Unmerged: true},
			WantPend:  true,
			WantCalls: []string{"reset --merge"},
		},
		{
			Name:     "a conflict with nothing to abort warns and stays pending",
			Script:   mergescript.Script{Merge: mergescript.Boom(), Unmerged: true},
			WantPend: true,
			WantWarn: "no in-progress operation",
		},
		{
			Name:     "a conflict whose abort fails warns and stays pending",
			Script:   mergescript.Script{Merge: mergescript.Boom(), Marker: "MERGE_HEAD", Unmerged: true, Abort: mergescript.CannotAbort()},
			WantPend: true,
			WantWarn: "worktree may be stuck",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) { tc.Run(t) })
	}
}
