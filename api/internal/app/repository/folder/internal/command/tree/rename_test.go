package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRenameFolder_TrimsAndBumpsTheRev(t *testing.T) {
	ax := spy.SeededTree(t)

	tree, err := spy.Send(t, ax, commandtree.RenameFolder(spy.TestSpace, "u-a", "  Ideas  "))

	require.NoError(t, err)
	renamed, _ := tree.Folder("u-a")
	assert.Equal(t, "Ideas", renamed.Style.Label)
	assert.Equal(t, uint64(2), renamed.Rev)
}

func TestRenameFolder_Refusals(t *testing.T) {
	cases := []struct {
		name  string
		id    string
		label string
		code  problem.Code
	}{
		{"unknown folder", "nowhere", "x", problem.NotFound},
		{"empty name", "u-a", "   ", problem.InvalidArgument},
		{"owned folder", "repo", "x", problem.Forbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			_, err := spy.Send(t, ax, commandtree.RenameFolder(spy.TestSpace, tc.id, tc.label))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
