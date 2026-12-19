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

func TestPlaceThread_PlacesAtTheRequestedPosition(t *testing.T) {
	cases := []struct {
		name  string
		id    domainthread.ID
		at    folder.Placement
		level string
		want  []string
	}{
		{"new thread at the top", "t-new", folder.Placement{Order: 0}, spy.NoParent, []string{"t-new", "u-a", "u-b", "repo"}},
		{"new thread into a folder", "t-new", folder.Placement{Folder: "u-b", Order: 0}, "u-b", []string{"t-new"}},
		{"new thread under a thread", "t-new", folder.Placement{Folder: "u-a", ParentThread: "t-a"}, "t-a", []string{"t-new"}},
		{"existing thread to another folder", "t-a", folder.Placement{Folder: "u-b"}, "u-b", []string{"t-a"}},
		{"existing thread to the top", "t-a", folder.Placement{Order: 1}, spy.NoParent, []string{"u-a", "t-a", "u-b", "repo"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			tree, err := spy.Send(t, ax, place.PlaceThread(spy.TestSpace, tc.id, tc.at, spy.WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, spy.Orders(tree, tc.level))
			spy.GapFree(t, tree)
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
			ax := spy.NewAsynx(t)
			tree := spy.WithThread(t, spy.Fixture(t, spy.TestSpace), "t-b", folder.Placement{Folder: "u-a"})
			spy.Seed(t, ax, spy.WithThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

			moved, err := spy.Send(t, ax, place.PlaceThread(spy.TestSpace, "t-sub", tc.at, spy.WorkingSet{}))

			require.NoError(t, err)
			got, placed := moved.Placement("t-sub")
			assert.True(t, placed)
			assert.Equal(t, tc.want, got)
			spy.GapFree(t, moved)
		})
	}
}

func TestPlaceThread_IdenticalCallsLeaveOneRow(t *testing.T) {
	ax := spy.SeededTree(t)
	at := folder.Placement{Folder: "u-b", Order: 0}

	first, err := spy.Send(t, ax, place.PlaceThread(spy.TestSpace, "t-new", at, spy.WorkingSet{}))
	require.NoError(t, err)
	_, err = spy.Send(t, ax, place.PlaceThread(spy.TestSpace, "t-new", at, spy.WorkingSet{}))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
	assert.Contains(t, first.Placements(), domainthread.ID("t-new"))
}

func TestPlaceThread_ToTheSamePlacementLeavesTheTreeUnchanged(t *testing.T) {
	ax := spy.NewAsynx(t)
	tree := spy.WithThread(t, spy.Fixture(t, spy.TestSpace), "t-b", folder.Placement{Folder: "u-a"})
	spy.Seed(t, ax, spy.WithThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

	_, err := spy.Send(t, ax, place.PlaceThread(spy.TestSpace, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}, spy.WorkingSet{}))

	require.ErrorIs(t, err, commandtree.ErrUnchanged)
}

func TestPlaceThread_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      domainthread.ID
		at      folder.Placement
		working spy.WorkingSet
		code    problem.Code
	}{
		{"no thread id", "", folder.Placement{}, spy.WorkingSet{}, problem.InvalidArgument},
		{"unknown folder", "t-new", folder.Placement{Folder: "nowhere"}, spy.WorkingSet{}, problem.NotFound},
		{"unknown parent thread", "t-new", folder.Placement{ParentThread: "nowhere"}, spy.WorkingSet{}, problem.NotFound},
		{"thread as folder", "t-new", folder.Placement{Folder: "t-a"}, spy.WorkingSet{}, problem.TreeNotAContainer},
		{"working thread moves", "t-a", folder.Placement{Folder: "u-b"}, spy.WorkingSet{"t-a": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			_, err := spy.Send(t, ax, place.PlaceThread(spy.TestSpace, tc.id, tc.at, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func TestPlaceThread_StartsFromAnEmptySpace(t *testing.T) {
	ax := spy.NewAsynx(t)

	tree, err := spy.Send(t, ax, place.PlaceThread(spy.TestSpace, "t-1", folder.Placement{}, spy.WorkingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"t-1"}, spy.Orders(tree, spy.NoParent))
}
