package settle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/testutil"
)

func TestAFailureIsJudgedAgainstTheStateBeforeIt(t *testing.T) {
	cases := []testutil.ScriptCase{
		{
			Name:    "a marker already present before the command is not aborted",
			Script:  testutil.Script{Merge: testutil.Boom(), Marker: "MERGE_HEAD", Existing: []string{"MERGE_HEAD"}},
			WantMsg: "boom",
		},
		{
			Name:    "unmerged paths already present before the command are not a new conflict",
			Script:  testutil.Script{Merge: testutil.Boom(), Unmerged: true, UnmergedBefore: true},
			WantMsg: "boom",
		},
		{
			Name:    "a new marker without a known operation fails the restore",
			Script:  testutil.Script{Merge: testutil.Boom(), Marker: "CHERRY_PICK_HEAD"},
			WantMsg: "no in-progress operation",
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
