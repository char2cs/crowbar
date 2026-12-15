package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type reparentActionCase struct {
	name   string
	values string
	kind   guest.ErrorKind
	moves  []string
}

func (tc reparentActionCase) run(t *testing.T) {
	w := newWorld()
	w.script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.script("/w/c", "base-old", "merge-base", "main", "feat/c")
	result, err := invoke(t, w, "git.reparent", guest.Call{FolderKey: cKey}, tc.values)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(w.moves, tc.moves) {
		t.Fatalf("moves = %v, want %v", w.moves, tc.moves)
	}
}

func TestReparentAction(t *testing.T) {
	cases := []reparentActionCase{
		{
			name:   "moves onto the owned target",
			values: `{"to-folder-id":"f2","to-owned-key":"wt:a","index":2}`,
			moves:  []string{"wt:c>wt:a"},
		},
		{name: "a target outside any owned folder", values: `{"to-folder-id":"f2","index":0}`, kind: guest.KindRefused},
		{name: "malformed values", values: `{"index":"x"}`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
