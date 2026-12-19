package reparent_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
)

type reparentActionCase struct {
	name   string
	values string
	Kind   problem.ErrorKind
	Moves  []string
}

func (tc reparentActionCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	result, err := fake.Invoke(t, w, "git.reparent", invocation.Call{FolderKey: fake.CKey}, tc.values)
	if tc.Kind != "" {
		fake.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(w.Moves(), tc.Moves) {
		t.Fatalf("moves = %v, want %v", w.Moves(), tc.Moves)
	}
}

func TestReparentAction(t *testing.T) {
	cases := []reparentActionCase{
		{
			name:   "moves onto the owned target",
			values: `{"to-owned-key":"wt:a"}`,
			Moves:  []string{"wt:c>wt:a"},
		},
		{name: "a target outside any owned folder", values: `{}`, Kind: problem.KindRefused},
		{name: "malformed values", values: `{"to-owned-key":5}`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
