package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDropThread_RemovesAPlacedThread(t *testing.T) {
	cases := []struct {
		name string
		id   domain.ThreadID
		want []string
	}{
		{"placed thread", "t-a", []string{"u-deep", "u-deep2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			tree, err := send(t, ax, command.DropThread(testSpace, tc.id, workingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, orders(tree, "u-a"))
			gapFree(t, tree)
		})
	}
}

func TestDropThread_OfAnUnplacedThreadLeavesTheTreeUnchanged(t *testing.T) {
	ax := seededTree(t)

	_, err := send(t, ax, command.DropThread(testSpace, "nowhere", workingSet{}))

	require.ErrorIs(t, err, command.ErrUnchanged)
}

func TestDropThread_RefusesAWorkingThread(t *testing.T) {
	ax := seededTree(t)

	_, err := send(t, ax, command.DropThread(testSpace, "t-a", workingSet{"t-a": true}))

	assert.Equal(t, problem.TreeSubtreeWorking, problem.CodeOf(err))
}

func TestDropThread_LiftsTheSubThreadsToTheDroppedParent(t *testing.T) {
	cases := []struct {
		name string
		drop domain.ThreadID
		want map[domain.ThreadID]folder.Placement
	}{
		{"top level thread", "t-a", map[domain.ThreadID]folder.Placement{
			"t-sub":  {Folder: "u-a", Order: 2},
			"t-sub2": {Folder: "u-a", ParentThread: "t-sub"},
		}},
		{"sub thread", "t-sub", map[domain.ThreadID]folder.Placement{
			"t-a":    {Folder: "u-a", Order: 2},
			"t-sub2": {Folder: "u-a", ParentThread: "t-a"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := newAsynx(t)
			tree := withThread(t, fixture(t, testSpace), "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"})
			tree = withThread(t, tree, "t-sub2", folder.Placement{Folder: "u-a", ParentThread: "t-sub"})
			seed(t, ax, tree)

			dropped, err := send(t, ax, command.DropThread(testSpace, tc.drop, workingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, dropped.Placements())
			gapFree(t, dropped)
		})
	}
}
