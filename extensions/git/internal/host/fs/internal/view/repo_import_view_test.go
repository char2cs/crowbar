package view_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
)

func TestRepoImportViewStatsAndReads(t *testing.T) {
	shown := view.RepoImport(seeded(t))
	found, err := shown.Stat("/repo/b.txt")
	if err != nil || !found {
		t.Fatalf("got %v, %v", found, err)
	}
	found, err = shown.Stat("/repo/none.txt")
	if err != nil || found {
		t.Fatalf("got %v, %v; want absent without error", found, err)
	}
	content, err := shown.Read("/repo/b.txt")
	if err != nil || string(content) != "data" {
		t.Fatalf("got %q, %v", content, err)
	}
}
