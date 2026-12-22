package collect_test

import (
	"slices"
	"testing"
)

func TestFallbackPushesListedPathsAnchored(t *testing.T) {
	w := New()
	w.Files[RepoRoot+"/.gitignore"] = ManyLines(1001)
	w.Listing = "build/\nout.log\r\n\n"
	RequireNoError(t, w.Syncer().Sync(Space, Repo()))
	want := []string{"/build/", "/out.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(w.Patterns[RepoKey], want) {
		t.Fatalf("patterns = %q, want %q", w.Patterns[RepoKey], want)
	}
	wantArgs := []string{RepoRoot, "-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory"}
	if !slices.Equal(w.ListCalls[0], wantArgs) {
		t.Fatalf("args = %q, want %q", w.ListCalls[0], wantArgs)
	}
}

func TestFallbackNotUsedUnderCap(t *testing.T) {
	w := New()
	w.Files[RepoRoot+"/.gitignore"] = ManyLines(900)
	RequireNoError(t, w.Syncer().Sync(Space, Repo()))
	if len(w.ListCalls) != 0 {
		t.Fatalf("ls-files ran under the cap: %q", w.ListCalls)
	}
}
