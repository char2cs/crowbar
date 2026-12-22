package settle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

func TestAFailureIsJudgedAgainstTheStateBeforeIt(t *testing.T) {
	cases := []mergescript.Case{
		{
			Name:    "a marker already present before the command is not aborted",
			Script:  mergescript.Script{Merge: mergescript.Boom(), Marker: "MERGE_HEAD", Existing: []string{"MERGE_HEAD"}},
			WantMsg: "boom",
		},
		{
			Name:    "unmerged paths already present before the command are not a new conflict",
			Script:  mergescript.Script{Merge: mergescript.Boom(), Unmerged: true, UnmergedBefore: true},
			WantMsg: "boom",
		},
		{
			Name:    "a new marker without a known operation fails the restore",
			Script:  mergescript.Script{Merge: mergescript.Boom(), Marker: "CHERRY_PICK_HEAD"},
			WantMsg: "no in-progress operation",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) { tc.Run(t) })
	}
}
