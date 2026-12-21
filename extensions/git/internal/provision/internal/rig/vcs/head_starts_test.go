package vcs_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type startCase struct {
	name   string
	parent lineage.Parent
	want   string
}

func (tc startCase) run(t *testing.T) {
	if got := vcs.NewHeadStarts().ParentStart("/repo", tc.parent); got != tc.want {
		t.Fatalf("ParentStart = %q, want %q", got, tc.want)
	}
}

func TestParentStartIsTheParentBranchOrHead(t *testing.T) {
	cases := []startCase{
		{name: "no branch", want: "HEAD"},
		{name: "named branch", parent: lineage.Parent{Branch: "feat"}, want: "feat"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
