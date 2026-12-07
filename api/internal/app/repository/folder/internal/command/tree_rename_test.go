package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRenameFolder_TrimsAndBumpsTheRev(t *testing.T) {
	ax := seededTree(t)

	tree, err := send(t, ax, command.RenameFolder(testSpace, "u-a", "  Ideas  "))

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
			ax := seededTree(t)

			_, err := send(t, ax, command.RenameFolder(testSpace, tc.id, tc.label))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
