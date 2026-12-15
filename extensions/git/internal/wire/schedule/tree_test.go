package schedule_test

import (
	"cmp"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type treeCase struct {
	name   string
	nested []string
	holder string
}

func (tc treeCase) run(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	parent := key
	for _, nested := range tc.nested {
		r.seed(nested, parent, "/"+nested, "")
		parent = nested
	}
	r.thread(cmp.Or(tc.holder, key))
	if err := r.deps().Chips.Pull(spaceID, key, schedule.PullOpen); err != nil {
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
