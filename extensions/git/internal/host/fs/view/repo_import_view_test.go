package view_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/view"
)

func TestRepoImportViewStatsAndReads(t *testing.T) {
	view := view.RepoImport(rootfix.Seeded(t))
	found, err := view.Stat("/repo/b.txt")
	if err != nil || !found {
		t.Fatalf("got %v, %v", found, err)
	}
	found, err = view.Stat("/repo/none.txt")
	if err != nil || found {
		t.Fatalf("got %v, %v; want absent without error", found, err)
	}
	content, err := view.Read("/repo/b.txt")
	if err != nil || string(content) != "data" {
		t.Fatalf("got %q, %v", content, err)
	}
}
