package mark_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
)

func TestOfRollsTheStrongestMarkUpToDirectories(t *testing.T) {
	got := mark.Of([]mark.Entry{
		{Path: "a/b/new.go", Kind: mark.KindUntracked},
		{Path: "a/b/gone.go", Kind: mark.KindDeleted},
		{Path: "a/skip.go", Kind: mark.KindIgnored},
		{Path: "top.go", Kind: mark.KindModified},
	})
	want := map[string]mark.Kind{"a/b/new.go": "U", "a/b/gone.go": "D", "top.go": "M", "a/b": "D", "a": "D"}
	if len(got) != len(want) {
		t.Fatalf("Of = %v", got)
	}
	for path, kind := range want {
		badge := got[path].Badge()
		if badge.Text == nil || *badge.Text != string(kind) {
			t.Fatalf("mark %q = %+v, want %q", path, badge, kind)
		}
	}
}

func TestOfKeepsAReportedDirectoryMark(t *testing.T) {
	got := mark.Of([]mark.Entry{
		{Path: "a", Kind: mark.KindAdded},
		{Path: "a/f.go", Kind: mark.KindDeleted},
	})
	if badge := got["a"].Badge(); *badge.Text != "A" {
		t.Fatalf("directory badge = %q", *badge.Text)
	}
}
