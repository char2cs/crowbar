package settle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/settlefix"
)

func TestAFailureIsJudgedAgainstTheStateBeforeIt(t *testing.T) {
	cases := []rootfix.ScriptCase{
		{
			Name:    "a marker already present before the command is not aborted",
			Script:  rootfix.Script{Merge: settlefix.Boom(), Marker: "MERGE_HEAD", Existing: []string{"MERGE_HEAD"}},
			WantMsg: "boom",
		},
		{
			Name:    "unmerged paths already present before the command are not a new conflict",
			Script:  rootfix.Script{Merge: settlefix.Boom(), Unmerged: true, UnmergedBefore: true},
			WantMsg: "boom",
		},
		{
			Name:    "a new marker without a known operation fails the restore",
			Script:  rootfix.Script{Merge: settlefix.Boom(), Marker: "CHERRY_PICK_HEAD"},
			WantMsg: "no in-progress operation",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
