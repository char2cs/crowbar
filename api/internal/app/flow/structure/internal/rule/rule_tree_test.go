package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const spaceID = "s1"

func nested() tree.Tree {
	repo := domainfolder.Restore(
		domainfolder.Folder{ID: "repo", Space: spaceID, Path: "/r"},
		domainfolder.ExtensionOwner(domainextension.ID("git")),
		"",
	)
	inside := domainfolder.Restore(domainfolder.Folder{ID: "inside", Space: spaceID, Parent: "repo"}, domainfolder.UserOwner(), "")
	outside := domainfolder.Restore(domainfolder.Folder{ID: "outside", Space: spaceID}, domainfolder.UserOwner(), "")
	return tree.Load(spaceID, []domainfolder.Folder{repo, inside, outside}, nil)
}

func TestOwnedAtOrAboveAndInheritedPath(t *testing.T) {
	tests := []struct {
		name  string
		from  string
		owned string
		path  string
	}{
		{name: "the folder itself", from: "repo", owned: "repo", path: "/r"},
		{name: "an ancestor", from: "inside", owned: "repo", path: "/r"},
		{name: "nothing above", from: "outside"},
		{name: "unknown folder", from: "gone"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nearest, found := rule.OwnedAtOrAbove(nested(), tc.from)

			assert.Equal(t, tc.owned != "", found)
			assert.Equal(t, tc.owned, nearest.ID)
			assert.Equal(t, tc.path, rule.InheritedPath(nested(), tc.from))
		})
	}
}
