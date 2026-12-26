package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
)

func TestADetachedFolderIsKnownByItsHead(t *testing.T) {
	cases := map[string]folder.Folder{
		"main": {Branch: "main", Head: "abc"},
		"abc":  {Head: "abc"},
		"":     {},
	}
	for want, at := range cases {
		if got := at.Ref(); got != want {
			t.Fatalf("Ref(%+v) = %q, want %q", at, got, want)
		}
	}
}
