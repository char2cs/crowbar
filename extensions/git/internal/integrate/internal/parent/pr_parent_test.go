package parent_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/parent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

type prParentCase struct {
	name   string
	key    string
	branch string
	setup  func(*fake.World)
	Moves  []string
	Failed bool
}

func (tc prParentCase) run(t *testing.T) {
	w := fake.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	err := w.Parenter().ParentFromPR(parent.PRParentRequest{Space: fake.Space, Key: tc.key, TargetBranch: tc.branch})
	if (err != nil) != tc.Failed {
		t.Fatalf("err = %v, want failure %v", err, tc.Failed)
	}
	if !slices.Equal(w.Moves, tc.Moves) {
		t.Fatalf("moves = %v, want %v", w.Moves, tc.Moves)
	}
}

func TestParentFromPR(t *testing.T) {
	cases := []prParentCase{
		{name: "adopts the worktree whose branch is the PR base", key: fake.CKey, branch: "feat/a", Moves: []string{"wt:c>wt:a"}},
		{name: "a PR with no base changes nothing", key: fake.CKey},
		{name: "an unknown base changes nothing", key: fake.CKey, branch: "feat/none"},
		{name: "an unknown row changes nothing", key: "wt:none", branch: "feat/a"},
		{name: "the base being the current parent changes nothing", key: fake.CKey, branch: "main"},
		{name: "a branch that already has a worktree parent keeps it", key: fake.BKey, branch: "feat/c"},
		{name: "a base that descends from the branch would be a cycle", key: fake.AKey, branch: "feat/b"},
		{name: "a base that is the branch itself is skipped", key: fake.CKey, branch: "feat/c"},
		{name: "a base in another repository is not a candidate", key: fake.CKey, branch: "feat/q"},
		{
			name:   "a locked branch keeps its place",
			key:    fake.CKey,
			branch: "feat/a",
			setup: func(w *fake.World) {
				w.Edit(fake.CKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{
			name:   "a placement that cannot be stored",
			key:    fake.CKey,
			branch: "feat/a",
			setup: func(w *fake.World) {
				w.Faults["move"] = fake.ErrBoom
			},
			Failed: true,
		},
		{
			name:   "folders that cannot be listed",
			key:    fake.CKey,
			branch: "feat/a",
			setup: func(w *fake.World) {
				w.Faults["list"] = fake.ErrBoom
			},
			Failed: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
