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

func TestPlaceThread_PlacesAtTheRequestedPosition(t *testing.T) {
	cases := []struct {
		name  string
		id    domainthread.ID
		at    folder.Placement
		level string
		want  []string
	}{
		{"new thread at the top", "t-new", folder.Placement{Order: 0}, NoParent, []string{"t-new", "u-a", "u-b", "repo"}},
		{"new thread into a folder", "t-new", folder.Placement{Folder: "u-b", Order: 0}, "u-b", []string{"t-new"}},
		{"new thread under a thread", "t-new", folder.Placement{Folder: "u-a", ParentThread: "t-a"}, "t-a", []string{"t-new"}},
		{"existing thread to another folder", "t-a", folder.Placement{Folder: "u-b"}, "u-b", []string{"t-a"}},
		{"existing thread to the top", "t-a", folder.Placement{Order: 1}, NoParent, []string{"u-a", "t-a", "u-b", "repo"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			tree, err := Send(t, ax, place.Thread(TestSpace, tc.id, tc.at))

			require.NoError(t, err)
			assert.Equal(t, tc.want, Orders(tree, tc.level))
			Ordered(t, tree)
		})
	}
}

func TestPlaceThread_AMovedSubThreadKeepsItsParent(t *testing.T) {
	cases := []struct {
		name string
		at   folder.Placement
		want folder.Placement
	}{
		{"into another folder", folder.Placement{Folder: "u-b"}, folder.Placement{Folder: "u-b", ParentThread: "t-a"}},
		{"under another thread", folder.Placement{Folder: "u-a", ParentThread: "t-b"}, folder.Placement{Folder: "u-a", ParentThread: "t-b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := NewAsynx(t)
			tree := WithThread(t, Fixture(t, TestSpace), "t-b", folder.Placement{Folder: "u-a"})
			Seed(t, ax, WithThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

			moved, err := Send(t, ax, place.Thread(TestSpace, "t-sub", tc.at))

			require.NoError(t, err)
			got, placed := moved.Placement("t-sub")
			assert.True(t, placed)
			assert.Equal(t, tc.want, got)
			Ordered(t, moved)
		})
	}
}

func TestExact_ASubThreadPutInAFolderLosesItsThreadParent(t *testing.T) {
	ax := NewAsynx(t)
	tree := WithThread(t, Fixture(t, TestSpace), "t-b", folder.Placement{Folder: "u-a"})
	Seed(t, ax, WithThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

	moved, err := Send(t, ax, place.Exact(TestSpace, "t-sub", folder.Drop{At: folder.Placement{Folder: "u-b"}}))

	require.NoError(t, err)
	got, placed := moved.Placement("t-sub")
	require.True(t, placed)
	assert.Equal(t, "u-b", got.Folder)
	assert.Empty(t, got.ParentThread)
}

func TestExact_StandsAboveTheRowThatFollowedItHoweverTheLevelChanged(t *testing.T) {
	ax := SeededTree(t)
	drop := folder.Drop{At: folder.Placement{Order: 0}, Following: []string{"not-there-yet", "repo"}}

	moved, err := Send(t, ax, place.Exact(TestSpace, "t-a", drop))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-a", "u-b", "t-a", "repo"}, Orders(moved, NoParent))
}

func TestRegression_AThreadWhoseParentIsGoneStandsInItsFolder(t *testing.T) {
	ax := SeededTree(t)
	drop := folder.Drop{At: folder.Placement{Folder: "u-b", ParentThread: "deleted"}}

	moved, err := Send(t, ax, place.Exact(TestSpace, "t-a", drop))

	require.NoError(t, err)
	assert.Equal(t, []string{"t-a"}, Orders(moved, "u-b"))
}

func TestPlaceThread_IdenticalCallsLeaveOneRow(t *testing.T) {
	ax := SeededTree(t)
	at := folder.Placement{Folder: "u-b", Order: 0}

	first, err := Send(t, ax, place.Thread(TestSpace, "t-new", at))
	require.NoError(t, err)
	_, err = Send(t, ax, place.Thread(TestSpace, "t-new", at))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
	assert.Contains(t, first.Placements(), domainthread.ID("t-new"))
}

func TestPlaceThread_ToTheSamePlacementLeavesTheTreeUnchanged(t *testing.T) {
	ax := NewAsynx(t)
	tree := WithThread(t, Fixture(t, TestSpace), "t-b", folder.Placement{Folder: "u-a"})
	Seed(t, ax, WithThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

	_, err := Send(t, ax, place.Thread(TestSpace, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
}

func TestPlaceThread_Refusals(t *testing.T) {
	cases := []struct {
		name string
		id   domainthread.ID
		at   folder.Placement
		code problem.Code
	}{
		{"no thread id", "", folder.Placement{}, problem.InvalidArgument},
		{"unknown folder", "t-new", folder.Placement{Folder: "nowhere"}, problem.NotFound},
		{"unknown parent thread", "t-new", folder.Placement{ParentThread: "nowhere"}, problem.NotFound},
		{"thread as folder", "t-new", folder.Placement{Folder: "t-a"}, problem.TreeNotAContainer},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			_, err := Send(t, ax, place.Thread(TestSpace, tc.id, tc.at))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func TestPlaceThread_StartsFromAnEmptySpace(t *testing.T) {
	ax := NewAsynx(t)

	tree, err := Send(t, ax, place.Thread(TestSpace, "t-1", folder.Placement{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"t-1"}, Orders(tree, NoParent))
}

func TestPlaceThread_APositionIsNotAnOrder(t *testing.T) {
	cases := []struct {
		name string
		id   domainthread.ID
		at   folder.Placement
		want []string
	}{
		{"moves to the position", "t-a", folder.Placement{Folder: "u-a", Order: 2}, []string{"t-front", "u-deep", "t-a", "u-deep2", "t-end"}},
		{"numbers a move that keeps its position", "t-end", folder.Placement{Folder: "u-a", Order: 4}, []string{"t-front", "u-deep", "u-deep2", "t-a", "t-end"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := NewAsynx(t)
			Seed(t, ax, gapped(t))

			moved, err := Send(t, ax, place.Thread(TestSpace, tc.id, tc.at))

			require.NoError(t, err)
			assert.Equal(t, tc.want, Orders(moved, "u-a"))
			Numbered(t, moved, "u-a")
		})
	}
}

func TestPlaceThread_NoPositionAskedKeepsTheThreadAtTheFront(t *testing.T) {
	ax := NewAsynx(t)
	Seed(t, ax, gapped(t))

	_, err := Send(t, ax, place.Thread(TestSpace, "t-front", folder.Placement{Folder: "u-a", Order: folder.NoPosition}))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
}

func TestPlaceThread_NoPositionAskedPutsAnotherThreadInFront(t *testing.T) {
	ax := NewAsynx(t)
	Seed(t, ax, gapped(t))

	moved, err := Send(t, ax, place.Thread(TestSpace, "t-end", folder.Placement{Folder: "u-a", Order: folder.NoPosition}))

	require.NoError(t, err)
	assert.Equal(t, []string{"t-end", "t-front", "u-deep", "u-deep2", "t-a"}, Orders(moved, "u-a"))
	before, after := gapped(t).Placements(), moved.Placements()
	assert.Equal(t, before["t-front"], after["t-front"])
	assert.Equal(t, before["t-a"], after["t-a"])
	assert.Equal(t, before["t-front"].Order-1, after["t-end"].Order)
}
