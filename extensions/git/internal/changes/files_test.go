package change_test

import (
	"reflect"
	"testing"

	changes "github.com/char2cs/crowbar/extensions/git/internal/changes"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

func TestFilesCarryTheReviewsStatusCountsAndSignature(t *testing.T) {
	cases := []struct {
		name    string
		summary diff.Summary
		want    changes.File
	}{
		{
			name:    "added",
			summary: diff.Summary{Path: "a", Status: diff.StatusAdded, Additions: 18},
			want:    changes.File{Path: "a", Status: "added", Added: 18, Signature: "A||18|0"},
		},
		{
			name:    "untracked reads as added",
			summary: diff.Summary{Path: "a", Status: diff.StatusUntracked, Additions: 3},
			want:    changes.File{Path: "a", Status: "added", Added: 3, Signature: "A||3|0"},
		},
		{
			name:    "deleted",
			summary: diff.Summary{Path: "a", Status: diff.StatusDeleted, Deletions: 9},
			want:    changes.File{Path: "a", Status: "deleted", Deleted: 9, Signature: "D||0|9"},
		},
		{
			name:    "renamed",
			summary: diff.Summary{Path: "n", OldPath: "o", Status: diff.StatusRenamed, Additions: 1, Deletions: 1},
			want:    changes.File{Path: "n", Status: "renamed", Added: 1, Deleted: 1, Signature: "R|o|1|1"},
		},
		{
			name:    "binary",
			summary: diff.Summary{Path: "logo.png", Status: diff.StatusModified, Additions: -1, Deletions: -1},
			want:    changes.File{Path: "logo.png", Status: "modified", Signature: "M||-1|-1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireFile(t, c.summary, c.want) })
	}
}

func requireFile(
	t *testing.T,
	summary diff.Summary,
	want changes.File,
) {
	t.Helper()
	w := newWorld()
	w.summaries = []diff.Summary{summary}
	files := read(t, w, childKey).Files
	if !reflect.DeepEqual(files, []changes.File{want}) {
		t.Fatalf("files = %+v, want %+v", files, want)
	}
}

func TestUncommittedListsTheUncommittedPathsInOrder(t *testing.T) {
	w := newWorld()
	w.summaries = []diff.Summary{
		{Path: "a", Status: diff.StatusModified, Uncommitted: true},
		{Path: "b", Status: diff.StatusModified},
		{Path: "c", Status: diff.StatusUntracked, Uncommitted: true},
	}
	if got := read(t, w, childKey).Merge.Uncommitted; !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("uncommitted = %v", got)
	}
}
