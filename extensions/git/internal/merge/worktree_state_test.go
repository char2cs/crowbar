package merge_test

import "testing"

func TestAFailureIsJudgedAgainstTheStateBeforeIt(t *testing.T) {
	cases := []scriptCase{
		{
			name:    "a marker already present before the command is not aborted",
			script:  script{merge: boom(), marker: "MERGE_HEAD", existing: []string{"MERGE_HEAD"}},
			wantMsg: "boom",
		},
		{
			name:    "unmerged paths already present before the command are not a new conflict",
			script:  script{merge: boom(), unmerged: true, unmergedBefore: true},
			wantMsg: "boom",
		},
		{
			name:    "a new marker without a known operation fails the restore",
			script:  script{merge: boom(), marker: "CHERRY_PICK_HEAD"},
			wantMsg: "no in-progress operation",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
