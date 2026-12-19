package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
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
			ax := spy.SeededTree(t)

			tree, err := spy.Send(t, ax, place.DropThread(spy.TestSpace, tc.id, spy.WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, spy.Orders(tree, "u-a"))
			spy.GapFree(t, tree)
		})
	}
}

func TestDropThread_OfAnUnplacedThreadLeavesTheTreeUnchanged(t *testing.T) {
	ax := spy.SeededTree(t)

	_, err := spy.Send(t, ax, place.DropThread(spy.TestSpace, "nowhere", spy.WorkingSet{}))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
}

func TestDropThread_RefusesAWorkingThread(t *testing.T) {
	ax := spy.SeededTree(t)

	_, err := spy.Send(t, ax, place.DropThread(spy.TestSpace, "t-a", spy.WorkingSet{"t-a": true}))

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
			ax := spy.NewAsynx(t)
			tree := spy.WithThread(t, spy.Fixture(t, spy.TestSpace), "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"})
			tree = spy.WithThread(t, tree, "t-sub2", folder.Placement{Folder: "u-a", ParentThread: "t-sub"})
			spy.Seed(t, ax, tree)

			dropped, err := spy.Send(t, ax, place.DropThread(spy.TestSpace, tc.drop, spy.WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, dropped.Placements())
			spy.GapFree(t, dropped)
		})
	}
}
