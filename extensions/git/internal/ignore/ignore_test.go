package ignore_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

func TestNewSyncsCollectedPatterns(t *testing.T) {
	w := world.New()
	w.Files[world.RepoRoot+"/.gitignore"] = "build/\n"
	world.RequireNoError(t, w.Syncer().Sync(world.Space, world.Repo()))
	want := []string{"build/", "!/.git/", "!/.git/**"}
	if got := w.Patterns[world.RepoKey]; !slices.Equal(got, want) {
		t.Fatalf("patterns = %q, want %q", got, want)
	}
}
