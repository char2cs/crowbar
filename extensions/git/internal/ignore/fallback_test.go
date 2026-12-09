package ignore_test

import (
	"slices"
	"testing"
)

func TestFallbackPushesListedPathsAnchored(t *testing.T) {
	w := newWorld()
	w.files[repoRoot+"/.gitignore"] = manyLines(1001)
	w.listing = "build/\nout.log\r\n\n"
	requireNoError(t, w.syncer().Sync(space, repo()))
	want := []string{"/build/", "/out.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(w.patterns[repoKey], want) {
		t.Fatalf("patterns = %q, want %q", w.patterns[repoKey], want)
	}
	wantArgs := []string{repoRoot, "-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory"}
	if !slices.Equal(w.listCalls[0], wantArgs) {
		t.Fatalf("args = %q, want %q", w.listCalls[0], wantArgs)
	}
}

func TestFallbackNotUsedUnderCap(t *testing.T) {
	w := newWorld()
	w.files[repoRoot+"/.gitignore"] = manyLines(900)
	requireNoError(t, w.syncer().Sync(space, repo()))
	if len(w.listCalls) != 0 {
		t.Fatalf("ls-files ran under the cap: %q", w.listCalls)
	}
}
