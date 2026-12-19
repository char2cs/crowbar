package collect_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

func TestFallbackPushesListedPathsAnchored(t *testing.T) {
	w := world.New()
	w.Files[world.RepoRoot+"/.gitignore"] = world.ManyLines(1001)
	w.Listing = "build/\nout.log\r\n\n"
	world.RequireNoError(t, w.Syncer().Sync(world.Space, world.Repo()))
	want := []string{"/build/", "/out.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(w.Patterns[world.RepoKey], want) {
		t.Fatalf("patterns = %q, want %q", w.Patterns[world.RepoKey], want)
	}
	wantArgs := []string{world.RepoRoot, "-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory"}
	if !slices.Equal(w.ListCalls[0], wantArgs) {
		t.Fatalf("args = %q, want %q", w.ListCalls[0], wantArgs)
	}
}

func TestFallbackNotUsedUnderCap(t *testing.T) {
	w := world.New()
	w.Files[world.RepoRoot+"/.gitignore"] = world.ManyLines(900)
	world.RequireNoError(t, w.Syncer().Sync(world.Space, world.Repo()))
	if len(w.ListCalls) != 0 {
		t.Fatalf("ls-files ran under the cap: %q", w.ListCalls)
	}
}
