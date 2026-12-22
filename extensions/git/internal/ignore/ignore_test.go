package ignore_test

import (
	"slices"
	"testing"
)

func TestNewSyncsCollectedPatterns(t *testing.T) {
	w := New()
	w.Files[RepoRoot+"/.gitignore"] = "build/\n"
	RequireNoError(t, w.Syncer().Sync(Space, Repo()))
	want := []string{"build/", "!/.git/", "!/.git/**"}
	if got := w.Patterns[RepoKey]; !slices.Equal(got, want) {
		t.Fatalf("patterns = %q, want %q", got, want)
	}
}
