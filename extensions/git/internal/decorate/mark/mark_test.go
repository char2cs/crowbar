package mark_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

type badgeToneFollowsTheKindCase struct {
	name  string
	entry mark.Entry
	want  view.Tone
}

func (tc badgeToneFollowsTheKindCase) run(t *testing.T) {
	badge := mark.Of([]mark.Entry{tc.entry})["f"].Badge()
	if badge.Tone != tc.want || *badge.Text != string(tc.entry.Kind) {
		t.Fatalf("Badge = %+v, want tone %v", badge, tc.want)
	}
}

func TestBadgeToneFollowsTheKind(t *testing.T) {
	tests := []badgeToneFollowsTheKindCase{
		{name: "added", entry: mark.Entry{Path: "f", Kind: mark.KindAdded}, want: view.TonePositive},
		{name: "untracked", entry: mark.Entry{Path: "f", Kind: mark.KindUntracked}, want: view.TonePositive},
		{name: "deleted", entry: mark.Entry{Path: "f", Kind: mark.KindDeleted}, want: view.ToneNegative},
		{name: "renamed", entry: mark.Entry{Path: "f", Kind: mark.KindRenamed}, want: view.ToneAccent},
		{name: "modified", entry: mark.Entry{Path: "f", Kind: mark.KindModified}, want: view.ToneWarning},
		{name: "conflicted", entry: mark.Entry{Path: "f", Kind: mark.KindModified, Conflicted: true}, want: view.ToneNegative},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestDirectoryRollupPrefersTheHigherRank(t *testing.T) {
	got := mark.Of([]mark.Entry{
		{Path: "d/a", Kind: mark.KindModified},
		{Path: "d/b", Kind: mark.KindModified, Conflicted: true},
		{Path: "d/c", Kind: mark.KindAdded},
	})
	if badge := got["d"].Badge(); badge.Tone != view.ToneNegative {
		t.Fatalf("d badge = %+v", badge)
	}
}
