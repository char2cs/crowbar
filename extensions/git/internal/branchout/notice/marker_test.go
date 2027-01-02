package notice_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
)

type markersCarryTheirToneTurnAndBranchCase struct {
	name       string
	got        notice.Notice
	wantTone   notice.Tone
	wantAction string
	wantText   string
	wanted     notice.Wanted
}

func (tc markersCarryTheirToneTurnAndBranchCase) run(t *testing.T) {
	failed := tc.got.Tone != tc.wantTone || tc.got.Action != tc.wantAction || tc.got.TurnID != "t1" || !strings.HasPrefix(tc.got.Text, tc.wantText)
	if failed {
		t.Fatalf("notice = %+v", tc.got)
	}
	if got := notice.WantedBy(tc.got); got != tc.wanted {
		t.Fatalf("WantedBy = %+v, want %+v", got, tc.wanted)
	}
}

func TestMarkersCarryTheirToneTurnAndBranch(t *testing.T) {
	wanted := notice.Wanted{Branch: "feat", Repository: "repo:/work/app"}
	tests := []markersCarryTheirToneTurnAndBranchCase{
		{name: "becoming", got: notice.Becoming(wanted, "t1"), wantTone: notice.ToneNeutral, wantText: notice.TextBecoming, wanted: wanted},
		{name: "arrived", got: notice.Arrived("feat", "/wt", "t1"), wantTone: notice.TonePositive, wantText: "Now on branch feat — working in /wt"},
		{name: "failed", got: notice.Failed(wanted, "boom", "t1"), wantTone: notice.ToneNegative, wantAction: notice.RetryAction, wantText: "Making a branch failed: boom", wanted: wanted},
		{name: "cancelled", got: notice.Cancelled("t1"), wantTone: notice.ToneNeutral, wantText: "Branch cancelled"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
