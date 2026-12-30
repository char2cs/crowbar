package tree_test

import (
	"testing"

	"github.com/char2cs/asynx"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestSubtreeCommands_RemoveARowInThreeSteps(t *testing.T) {
	ax := SeededTree(t)

	marked, err := Send(t, ax, commandtree.MarkRemoving(TestSpace, "u-a"))
	require.NoError(t, err)
	lifted, err := Send(t, ax, commandtree.Lift(TestSpace, "u-a", []thread.ID{"t-a"}, marked))
	require.NoError(t, err)
	removed, err := Send(t, ax, commandtree.RemoveSubtree(TestSpace, "u-a", nil))
	require.NoError(t, err)

	abandoned, err := Send(t, NewMarked(t), commandtree.UnmarkRemoving(TestSpace, "u-a"))
	require.NoError(t, err)
	usable, _ := abandoned.Folder("u-deep")
	assert.False(t, usable.Removing)
	row, _ := marked.Folder("u-deep")
	assert.True(t, row.Removing)
	assert.Equal(t, "t-a", Orders(lifted, NoParent)[0])
	assert.Equal(t, []string{"t-a", "u-b", "repo"}, Orders(removed, NoParent))
}

func TestSubtreeCommands_Refused(t *testing.T) {
	cases := []struct {
		name string
		cmd  commandtree.Edit
		code problem.Code
	}{
		{"marking an unknown row", commandtree.MarkRemoving(TestSpace, "nowhere"), problem.NotFound},
		{"lifting from an unknown row", commandtree.Lift(TestSpace, "nowhere", nil, Fixture(t, TestSpace)), problem.NotFound},
		{"removing with a chat that stays", commandtree.RemoveSubtree(TestSpace, "u-a", nil), problem.Conflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			_, err := Send(t, ax, tc.cmd)

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func NewMarked(
	t *testing.T,
) asynx.Asynx[ledger.Aggregate] {
	t.Helper()
	ax := SeededTree(t)
	_, err := Send(t, ax, commandtree.MarkRemoving(TestSpace, "u-a"))
	require.NoError(t, err)
	return ax
}
