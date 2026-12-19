package lifecycle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	domainmerge "github.com/char2cs/crowbar/extensions/git/internal/merge"
)

func TestNoteFor(t *testing.T) {
	cases := []struct {
		name    string
		outcome domainmerge.Outcome
		want    string
	}{
		{name: "a clean merge", outcome: domainmerge.Outcome{ParentTip: "tip"}},
		{name: "conflicts pending", outcome: domainmerge.Outcome{ConflictsPending: true}, want: "conflicts pending"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lifecycle.NoteFor(tc.outcome); got != tc.want {
				t.Fatalf("NoteFor = %q, want %q", got, tc.want)
			}
		})
	}
}
