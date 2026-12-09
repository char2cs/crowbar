package merge_test

import "testing"

func TestAbortPicksTheCommandForTheOperationInProgress(t *testing.T) {
	cases := []scriptCase{
		{
			name:      "rebase",
			script:    script{merge: boom(), marker: "rebase-merge"},
			wantMsg:   "boom",
			wantCalls: []string{"rebase --abort"},
		},
		{
			name:      "apply-style rebase",
			script:    script{merge: boom(), marker: "rebase-apply"},
			wantMsg:   "boom",
			wantCalls: []string{"rebase --abort"},
		},
		{
			name:      "squash",
			script:    script{merge: boom(), marker: "SQUASH_HEAD"},
			wantMsg:   "boom",
			wantCalls: []string{"reset --merge"},
		},
		{
			name:      "pending squash message",
			script:    script{merge: boom(), marker: "SQUASH_MSG", unmerged: true},
			wantPend:  true,
			wantCalls: []string{"reset --merge"},
		},
		{
			name:     "a conflict with nothing to abort warns and stays pending",
			script:   script{merge: boom(), unmerged: true},
			wantPend: true,
			wantWarn: "no in-progress operation",
		},
		{
			name:     "a conflict whose abort fails warns and stays pending",
			script:   script{merge: boom(), marker: "MERGE_HEAD", unmerged: true, abort: cannotAbort()},
			wantPend: true,
			wantWarn: "worktree may be stuck",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
