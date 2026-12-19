package setup_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

type defaultCase struct {
	name  string
	setup func(w *rig.World)
	key   string
}

func (c defaultCase) run(t *testing.T) {
	w := rig.NewWorld()
	w.Local["main"] = true
	w.Local["develop"] = true
	w.Local["trunk"] = true
	c.setup(w)
	w.Repo(t, "")
	if !slices.Contains(w.Keys(), c.key) {
		t.Fatalf("keys = %v, want %s", w.Keys(), c.key)
	}
}

func TestDefaultBranchWhenTheForgeListsNone(t *testing.T) {
	tests := []defaultCase{
		{
			name:  "the first verified candidate",
			setup: func(w *rig.World) { w.Verified["develop"] = true; w.Verified["master"] = true },
			key:   rig.DevelopKey,
		},
		{
			name:  "the checked out branch",
			setup: func(w *rig.World) { w.Head = "refs/heads/trunk" },
			key:   rig.RepoKey + "/wt:/home/u/.crowbar/spaces/space-1/git/trunk.1",
		},
		{
			name:  "main when nothing is known",
			setup: func(_ *rig.World) {},
			key:   rig.RepoKey + "/wt:/home/u/.crowbar/spaces/space-1/git/main.1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
