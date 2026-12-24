package view_test

import (
	"testing"

	fsfake "github.com/char2cs/crowbar/extensions/git/tests/fake/fs"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
)

func TestIgnoreViewListsAndReads(t *testing.T) {
	shown := view.Ignore(seeded(t))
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
