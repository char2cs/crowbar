package setup_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/guardfix"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

type defaultCase struct {
	name  string
	setup func(w *rootfix.World)
	key   string
}

func (c defaultCase) run(t *testing.T) {
	w := rootfix.NewWorld()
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
			setup: func(w *rootfix.World) { w.Verified["develop"] = true; w.Verified["master"] = true },
			key:   guardfix.DevelopKey,
		},
		{
			name:  "the checked out branch",
			setup: func(w *rootfix.World) { w.Head = "refs/heads/trunk" },
			key:   rootfix.RepoKey + "/wt:/home/u/.crowbar/spaces/space-1/git/trunk.1",
		},
		{
			name:  "main when nothing is known",
			setup: func(_ *rootfix.World) {},
			key:   rootfix.RepoKey + "/wt:/home/u/.crowbar/spaces/space-1/git/main.1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
