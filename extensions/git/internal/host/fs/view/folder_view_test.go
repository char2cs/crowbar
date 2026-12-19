package view_test

import (
	"slices"
	"testing"

	domainrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/view"
)

func TestFolderViewListsAndReads(t *testing.T) {
	view := view.Folder(rootfix.Seeded(t))
	got, err := view.ReadDir("/repo")
	want := []domainrepo.Entry{{Name: "b.txt"}, {Name: "sub", Dir: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	content, err := view.ReadFile("/repo/b.txt")
	if err != nil || string(content) != "data" {
		t.Fatalf("got %q, %v", content, err)
	}
}
