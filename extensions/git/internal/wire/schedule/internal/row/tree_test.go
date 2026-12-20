package row_test

import (
	"cmp"
	"testing"

	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type treeCase struct {
	name   string
	nested []string
	holder string
}

func (tc treeCase) run(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(featBranch, r.repoKey())
	parent := key
	for _, nested := range tc.nested {
		r.seed(nested, parent, "/"+nested, "")
		parent = nested
	}
	r.seedThread(cmp.Or(tc.holder, key))
	if err := r.deps().Chips.Pull(spaceID, key, pr.PullOpen); err != nil {
		t.Fatalf("Pull: %v", err)
	}
	requireEqual(t, r.reviewIcon(), "git-pull-request")
}

func TestTreeReachesThreadsInEveryNestedUserFolder(t *testing.T) {
	cases := []treeCase{
		{"checkout itself", nil, ""},
		{"user folder", []string{"user:1"}, "user:1"},
		{"user folder inside a user folder", []string{"user:1", "user:2"}, "user:2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
