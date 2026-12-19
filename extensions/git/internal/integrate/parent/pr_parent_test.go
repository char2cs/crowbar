package parent_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/parent"
)

type prParentCase struct {
	name   string
	key    string
	branch string
	setup  func(*rootfix.World)
	Moves  []string
	Failed bool
}

func (tc prParentCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	err := w.Service().ParentFromPR(parent.PRParentRequest{Space: rootfix.Space, Key: tc.key, TargetBranch: tc.branch})
	if (err != nil) != tc.Failed {
		t.Fatalf("err = %v, want failure %v", err, tc.Failed)
	}
	if !slices.Equal(w.Moves, tc.Moves) {
		t.Fatalf("moves = %v, want %v", w.Moves, tc.Moves)
	}
}

func TestParentFromPR(t *testing.T) {
	cases := []prParentCase{
		{name: "adopts the worktree whose branch is the PR base", key: rootfix.CKey, branch: "feat/a", Moves: []string{"wt:c>wt:a"}},
		{name: "a PR with no base changes nothing", key: rootfix.CKey},
		{name: "an unknown base changes nothing", key: rootfix.CKey, branch: "feat/none"},
		{name: "an unknown row changes nothing", key: "wt:none", branch: "feat/a"},
		{name: "the base being the current parent changes nothing", key: rootfix.CKey, branch: "main"},
		{name: "a branch that already has a worktree parent keeps it", key: rootfix.BKey, branch: "feat/c"},
		{name: "a base that descends from the branch would be a cycle", key: rootfix.AKey, branch: "feat/b"},
		{name: "a base that is the branch itself is skipped", key: rootfix.CKey, branch: "feat/c"},
		{name: "a base in another repository is not a candidate", key: rootfix.CKey, branch: "feat/q"},
		{
			name:   "a locked branch keeps its place",
			key:    rootfix.CKey,
			branch: "feat/a",
			setup: func(w *rootfix.World) {
				w.Edit(rootfix.CKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{
			name:   "a placement that cannot be stored",
			key:    rootfix.CKey,
			branch: "feat/a",
			setup: func(w *rootfix.World) {
				w.Faults["move"] = rootfix.ErrBoom
			},
			Failed: true,
		},
		{
			name:   "folders that cannot be listed",
			key:    rootfix.CKey,
			branch: "feat/a",
			setup: func(w *rootfix.World) {
				w.Faults["list"] = rootfix.ErrBoom
			},
			Failed: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
