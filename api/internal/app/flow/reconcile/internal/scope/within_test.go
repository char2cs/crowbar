package scope_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func folderUnder(
	t *testing.T,
	id string,
	parent string,
) domainfolder.Folder {
	t.Helper()
	made, err := domainfolder.New(id, "s1", domainfolder.UserOwner(), "")
	require.NoError(t, err)
	made.Parent = parent
	return made
}

func nested(
	t *testing.T,
) tree.Tree {
	t.Helper()
	return tree.Load("s1", []domainfolder.Folder{folderUnder(t, "top", ""), folderUnder(t, "mid", "top"), folderUnder(t, "leaf", "mid")}, nil)
}

func TestWithin(t *testing.T) {
	tests := []struct {
		name string
		held string
		root string
		want bool
	}{
		{name: "the space root holds everything", held: "leaf", want: true},
		{name: "a folder is within itself", held: "mid", root: "mid", want: true},
		{name: "an ancestor holds it", held: "leaf", root: "top", want: true},
		{name: "a child does not hold its parent", held: "top", root: "leaf"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			layout := nested(t)
			held, found := layout.Folder(tc.held)
			require.True(t, found)

			assert.Equal(t, tc.want, scope.Within(layout, held, tc.root))
		})
	}
}
