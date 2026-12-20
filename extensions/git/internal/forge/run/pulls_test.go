package run_test

import (
	"testing"

	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type branchPullPrefersOpenThenNewestCase struct {
	name  string
	pulls []forgepull.Pull
	want  int
}

func (tc branchPullPrefersOpenThenNewestCase) run(t *testing.T) {
	info, err := run.NewCLIRunner(nil).BranchPull("/r", "feat", tc.pulls)
	failed := err != nil || (tc.want == 0) != (info == nil) || (info != nil && info.Number != tc.want)
	if failed {
		t.Fatalf("BranchPull = %+v, %v", info, err)
	}
}

func TestBranchPullPrefersOpenThenNewest(t *testing.T) {
	tests := []branchPullPrefersOpenThenNewestCase{
		{name: "none", want: 0},
		{name: "open beats newer closed", pulls: []forgepull.Pull{{Number: 1, Status: forgepull.StatusOpen}, {Number: 5, Status: "closed"}}, want: 1},
		{name: "newest among open", pulls: []forgepull.Pull{{Number: 1, Status: forgepull.StatusOpen}, {Number: 3, Status: forgepull.StatusOpen}}, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestLinksMirrorEveryPull(t *testing.T) {
	got := run.Links([]forgepull.Pull{{Number: 1, Head: "a", Base: "main"}, {Number: 2}})
	failed := len(got) != 2 || got[0].Number != 1 || got[0].Head != "a" || got[0].Base != "main"
	if failed {
		t.Fatalf("Links = %+v", got)
	}
	if empty := run.Links(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("Links(nil) = %v", empty)
	}
}
