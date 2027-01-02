package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
			Ordered(t, tree)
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
			Ordered(t, dropped)
		})
	}
}

func gapped(
	t *testing.T,
) domaintree.Tree {
	t.Helper()
	tree := Fixture(t, TestSpace)
	front, err := tree.InsertThread("t-front", folder.Placement{Folder: "u-a"}, 0)
	require.NoError(t, err)
	return WithThread(t, front, "t-end", folder.Placement{Folder: "u-a"})
}

func TestDropThread_LiftsTheSubThreadsToItsPlaceInAGappedLevel(t *testing.T) {
	ax := NewAsynx(t)
	Seed(t, ax, WithThread(t, gapped(t), "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

	dropped, err := Send(t, ax, place.DropThread(TestSpace, "t-a", WorkingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"t-front", "u-deep", "u-deep2", "t-sub", "t-end"}, Orders(dropped, "u-a"))
}

func TestRegression_DropThreadLiftsTheWorktreesUnderIt(t *testing.T) {
	ax := NewAsynx(t)
	tree := WithThread(t, Fixture(t, TestSpace), "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"})
	owner := folder.ExtensionOwner("git")
	made, err := folder.New("wt-sub", TestSpace, owner, "wt:sub")
	require.NoError(t, err)
	made.Parent = "u-a"
	made.Style.Label = "sub"
	tree, err = tree.InsertFolder(folder.Restore(made, owner, "t-sub"), 0)
	require.NoError(t, err)
	Seed(t, ax, tree)

	dropped, err := Send(t, ax, place.DropThread(TestSpace, "t-a", WorkingSet{"t-sub": true}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-deep", "u-deep2", "wt-sub"}, Orders(dropped, "u-a"))
	kept, _ := dropped.Folder("wt-sub")
	assert.Equal(t, domainthread.ID("t-sub"), kept.ForThread())
}
