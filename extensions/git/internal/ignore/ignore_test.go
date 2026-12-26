package ignore_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

func TestNewSyncsCollectedPatterns(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.RepoRoot+"/.gitignore"] = "build/\n"
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, ignorefile.Repo()))
	want := []string{"build/", "!/.git/", "!/.git/**"}
	if got := w.Patterns[ignorefile.RepoKey]; !slices.Equal(got, want) {
		t.Fatalf("patterns = %q, want %q", got, want)
	}
}
