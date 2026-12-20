package row_test

import (
	"cmp"
	"testing"

	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
)

type treeCase struct {
	name   string
	nested []string
	holder string
}

func (tc treeCase) run(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	parent := key
	for _, nested := range tc.nested {
		r.Seed(nested, parent, "/"+nested, "")
		parent = nested
	}
	r.Thread(cmp.Or(tc.holder, key))
	if err := r.Deps().Chips.Pull(rig.SpaceID, key, pr.PullOpen); err != nil {
		t.Fatalf("Pull: %v", err)
	}
	rig.RequireEqual(t, r.ReviewIcon(), "git-pull-request")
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
