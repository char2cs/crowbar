package checkout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

func TestADetachedCheckoutIsKnownByItsHead(t *testing.T) {
	cases := map[string]checkout.Entry{
		"main": {Branch: "main", Head: "abc"},
		"abc":  {Head: "abc"},
		"":     {},
	}
	for want, entry := range cases {
		if got := entry.Ref(); got != want {
			t.Fatalf("Ref(%+v) = %q, want %q", entry, got, want)
		}
	}
}

type atCase struct {
	name string
	path string
	want bool
}

func (tc atCase) run(t *testing.T) {
	entry := checkout.Entry{Path: "/mnt/disk/spaces/s1/git/feat.1"}
	if got := entry.At(tc.path); got != tc.want {
		t.Fatalf("At(%q) = %v, want %v", tc.path, got, tc.want)
	}
}

func TestAtKnowsAFolderBehindASymlinkedParent(t *testing.T) {
	cases := []atCase{
		{name: "as git spells it", path: "/mnt/disk/spaces/s1/git/feat.1", want: true},
		{name: "through a link", path: "/home/u/.crowbar/spaces/s1/git/feat.1", want: true},
		{name: "another worktree", path: "/mnt/disk/spaces/s1/git/feat.2"},
		{name: "the same name in another space", path: "/mnt/disk/spaces/s2/git/feat.1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
