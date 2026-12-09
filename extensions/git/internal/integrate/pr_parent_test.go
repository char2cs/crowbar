package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

type prParentCase struct {
	name   string
	key    string
	branch string
	setup  func(*world)
	moves  []string
	failed bool
}

func (tc prParentCase) run(t *testing.T) {
	w := newWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	err := w.service().ParentFromPR(integrate.PRParentRequest{Space: space, Key: tc.key, TargetBranch: tc.branch})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.moves, tc.moves) {
		t.Fatalf("moves = %v, want %v", w.moves, tc.moves)
	}
}

func TestParentFromPR(t *testing.T) {
	cases := []prParentCase{
		{name: "adopts the worktree whose branch is the PR base", key: cKey, branch: "feat/a", moves: []string{"wt:c>wt:a"}},
		{name: "a PR with no base changes nothing", key: cKey},
		{name: "an unknown base changes nothing", key: cKey, branch: "feat/none"},
		{name: "an unknown row changes nothing", key: "wt:none", branch: "feat/a"},
		{name: "the base being the current parent changes nothing", key: cKey, branch: "main"},
		{name: "a branch that already has a worktree parent keeps it", key: bKey, branch: "feat/c"},
		{name: "a base that descends from the branch would be a cycle", key: aKey, branch: "feat/b"},
		{name: "a base that is the branch itself is skipped", key: cKey, branch: "feat/c"},
		{name: "a base in another repository is not a candidate", key: cKey, branch: "feat/q"},
		{
			name:   "a locked branch keeps its place",
			key:    cKey,
			branch: "feat/a",
			setup: func(w *world) {
				w.edit(cKey, func(f *integrate.Folder) { f.Locked = true })
			},
		},
		{
			name:   "a placement that cannot be stored",
			key:    cKey,
			branch: "feat/a",
			setup: func(w *world) {
				w.faults["move"] = errBoom
			},
			failed: true,
		},
		{
			name:   "folders that cannot be listed",
			key:    cKey,
			branch: "feat/a",
			setup: func(w *world) {
				w.faults["list"] = errBoom
			},
			failed: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
