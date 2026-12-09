package repoimport_test

import (
	"slices"
	"testing"
)

type defaultCase struct {
	name  string
	setup func(w *world)
	key   string
}

func (c defaultCase) run(t *testing.T) {
	w := newWorld()
	w.local["main"] = true
	w.local["develop"] = true
	w.local["trunk"] = true
	c.setup(w)
	w.repo(t, "")
	if !slices.Contains(w.keys(), c.key) {
		t.Fatalf("keys = %v, want %s", w.keys(), c.key)
	}
}

func TestDefaultBranchWhenTheForgeListsNone(t *testing.T) {
	tests := []defaultCase{
		{
			name:  "the first verified candidate",
			setup: func(w *world) { w.verified["develop"] = true; w.verified["master"] = true },
			key:   developKey,
		},
		{
			name:  "the checked out branch",
			setup: func(w *world) { w.head = "refs/heads/trunk" },
			key:   repoKey + "/wt:/home/u/.crowbar/spaces/space-1/git/trunk.1",
		},
		{
			name:  "main when nothing is known",
			setup: func(_ *world) {},
			key:   repoKey + "/wt:/home/u/.crowbar/spaces/space-1/git/main.1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
