package collect_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/testutil"
)

func TestFallbackPushesListedPathsAnchored(t *testing.T) {
	w := testutil.NewWorld()
	w.Files[testutil.RepoRoot+"/.gitignore"] = testutil.ManyLines(1001)
	w.Listing = "build/\nout.log\r\n\n"
	testutil.RequireNoError(t, w.Syncer().Sync(testutil.Space, testutil.Repo()))
	want := []string{"/build/", "/out.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(w.Patterns[testutil.RepoKey], want) {
		t.Fatalf("patterns = %q, want %q", w.Patterns[testutil.RepoKey], want)
	}
	wantArgs := []string{testutil.RepoRoot, "-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory"}
	if !slices.Equal(w.ListCalls[0], wantArgs) {
		t.Fatalf("args = %q, want %q", w.ListCalls[0], wantArgs)
	}
}

func TestFallbackNotUsedUnderCap(t *testing.T) {
	w := testutil.NewWorld()
	w.Files[testutil.RepoRoot+"/.gitignore"] = testutil.ManyLines(900)
	testutil.RequireNoError(t, w.Syncer().Sync(testutil.Space, testutil.Repo()))
	if len(w.ListCalls) != 0 {
		t.Fatalf("ls-files ran under the cap: %q", w.ListCalls)
	}
}
