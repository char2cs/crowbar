package collect_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

func TestFallbackPushesListedPathsAnchored(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.RepoRoot+"/.gitignore"] = ignorefile.ManyLines(1001)
	w.Listing = "build/\nout.log\r\n\n"
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, ignorefile.Repo()))
	want := []string{"/build/", "/out.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(w.Patterns[ignorefile.RepoKey], want) {
		t.Fatalf("patterns = %q, want %q", w.Patterns[ignorefile.RepoKey], want)
	}
	wantArgs := []string{ignorefile.RepoRoot, "-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory"}
	if !slices.Equal(w.ListCalls[0], wantArgs) {
		t.Fatalf("args = %q, want %q", w.ListCalls[0], wantArgs)
	}
}

func TestFallbackNotUsedUnderCap(t *testing.T) {
	w := ignorefile.New()
	w.Files[ignorefile.RepoRoot+"/.gitignore"] = ignorefile.ManyLines(900)
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, ignorefile.Repo()))
	if len(w.ListCalls) != 0 {
		t.Fatalf("ls-files ran under the cap: %q", w.ListCalls)
	}
}
