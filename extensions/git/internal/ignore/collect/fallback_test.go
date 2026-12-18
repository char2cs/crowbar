package collect_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/rootfix"
)

func TestFallbackPushesListedPathsAnchored(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files[rootfix.RepoRoot+"/.gitignore"] = rootfix.ManyLines(1001)
	w.Listing = "build/\nout.log\r\n\n"
	rootfix.RequireNoError(t, w.Syncer().Sync(rootfix.Space, rootfix.Repo()))
	want := []string{"/build/", "/out.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(w.Patterns[rootfix.RepoKey], want) {
		t.Fatalf("patterns = %q, want %q", w.Patterns[rootfix.RepoKey], want)
	}
	wantArgs := []string{rootfix.RepoRoot, "-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory"}
	if !slices.Equal(w.ListCalls[0], wantArgs) {
		t.Fatalf("args = %q, want %q", w.ListCalls[0], wantArgs)
	}
}

func TestFallbackNotUsedUnderCap(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files[rootfix.RepoRoot+"/.gitignore"] = rootfix.ManyLines(900)
	rootfix.RequireNoError(t, w.Syncer().Sync(rootfix.Space, rootfix.Repo()))
	if len(w.ListCalls) != 0 {
		t.Fatalf("ls-files ran under the cap: %q", w.ListCalls)
	}
}
