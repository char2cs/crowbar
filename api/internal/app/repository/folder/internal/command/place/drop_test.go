package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestDropThread_RemovesAPlacedThread(t *testing.T) {
	cases := []struct {
		name string
		id   domainthread.ID
		want []string
	}{
		{"placed thread", "t-a", []string{"u-deep", "u-deep2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			tree, err := Send(t, ax, place.DropThread(TestSpace, tc.id, WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, Orders(tree, "u-a"))
			GapFree(t, tree)
		})
	}
}

func TestDropThread_OfAnUnplacedThreadLeavesTheTreeUnchanged(t *testing.T) {
	ax := SeededTree(t)

	_, err := Send(t, ax, place.DropThread(TestSpace, "nowhere", WorkingSet{}))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
}

func TestDropThread_RefusesAWorkingThread(t *testing.T) {
	ax := SeededTree(t)

	_, err := Send(t, ax, place.DropThread(TestSpace, "t-a", WorkingSet{"t-a": true}))

	assert.Equal(t, problem.TreeSubtreeWorking, problem.CodeOf(err))
}

func TestDropThread_LiftsTheSubThreadsToTheDroppedParent(t *testing.T) {
	cases := []struct {
		name string
		drop domainthread.ID
		want map[domainthread.ID]folder.Placement
	}{
		{"top level thread", "t-a", map[domainthread.ID]folder.Placement{
			"t-sub":  {Folder: "u-a", Order: 2},
			"t-sub2": {Folder: "u-a", ParentThread: "t-sub"},
		}},
		{"sub thread", "t-sub", map[domainthread.ID]folder.Placement{
			"t-a":    {Folder: "u-a", Order: 2},
			"t-sub2": {Folder: "u-a", ParentThread: "t-a"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := NewAsynx(t)
			tree := WithThread(t, Fixture(t, TestSpace), "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"})
			tree = WithThread(t, tree, "t-sub2", folder.Placement{Folder: "u-a", ParentThread: "t-sub"})
			Seed(t, ax, tree)

			dropped, err := Send(t, ax, place.DropThread(TestSpace, tc.drop, WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, dropped.Placements())
			GapFree(t, dropped)
		})
	}
}
