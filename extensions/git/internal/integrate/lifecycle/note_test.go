package lifecycle_test

import (
	"testing"

	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
)

type noteForCase struct {
	name    string
	outcome plan.Outcome
	want    string
}

func (tc noteForCase) run(t *testing.T) {
	if got := lifecycle.NoteFor(tc.outcome); got != tc.want {
		t.Fatalf("NoteFor = %q, want %q", got, tc.want)
	}
}

func TestNoteFor(t *testing.T) {
	cases := []noteForCase{
		{name: "a clean merge", outcome: plan.Outcome{ParentTip: "tip"}},
		{name: "conflicts pending", outcome: plan.Outcome{ConflictsPending: true}, want: "conflicts pending"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
