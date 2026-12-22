package view_test

import (
	"slices"
	"testing"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"

	fsfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/fs"
	domainrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
)

func TestFolderViewListsAndReads(t *testing.T) {
	shown := view.Folder(seeded(t))
	got, err := shown.ReadDir("/repo")
	want := []domainrepo.Entry{{Name: "b.txt"}, {Name: "sub", Dir: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	content, err := shown.ReadFile("/repo/b.txt")
	if err != nil || string(content) != "data" {
		t.Fatalf("got %q, %v", content, err)
	}
}

func seeded(t *testing.T) entry.Files {
	t.Helper()
	files, err := fsfake.Seeded()
	if err != nil {
		t.Fatal(err)
	}
	return files
}
