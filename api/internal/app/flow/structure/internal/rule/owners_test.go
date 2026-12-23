package rule_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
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

type owners []domainextension.ID

func (o owners) On(
	id domainextension.ID,
) bool {
	return slices.Contains(o, id)
}

func TestRequireOwnerOnAt(t *testing.T) {
	git := domainextension.ID("git")
	tests := []struct {
		name string
		on   owners
		from string
		want error
	}{
		{name: "owner on", on: owners{git}, from: "inside"},
		{name: "owner off", from: "inside", want: refusal.RuleOwnerOff{Extension: git}},
		{name: "outside any owned folder", from: "outside"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := rule.RequireOwnerOnAt(tc.on, nested(), tc.from)

			assert.Equal(t, tc.want, err)
		})
	}
}

func TestRequireOwnerOnNamesTheOwner(t *testing.T) {
	stored, found := nested().Folder("repo")
	require.True(t, found)

	err := rule.RequireOwnerOn(owners{}, stored)

	require.ErrorIs(t, err, refusal.ErrOwnerOff)
	assert.Equal(t, domainextension.ID("git"), rule.OwnerOf(stored))
}
