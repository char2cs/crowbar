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

func TestPlaceThread_PlacesAtTheRequestedPosition(t *testing.T) {
	cases := []struct {
		name  string
		id    domain.ThreadID
		at    folder.Placement
		level string
		want  []string
	}{
		{"new thread at the top", "t-new", folder.Placement{Order: 0}, noParent, []string{"t-new", "u-a", "u-b", "repo"}},
		{"new thread into a folder", "t-new", folder.Placement{Folder: "u-b", Order: 0}, "u-b", []string{"t-new"}},
		{"new thread under a thread", "t-new", folder.Placement{Folder: "u-a", ParentThread: "t-a"}, "t-a", []string{"t-new"}},
		{"existing thread to another folder", "t-a", folder.Placement{Folder: "u-b"}, "u-b", []string{"t-a"}},
		{"existing thread to the top", "t-a", folder.Placement{Order: 1}, noParent, []string{"u-a", "t-a", "u-b", "repo"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			tree, err := send(t, ax, command.PlaceThread(testSpace, tc.id, tc.at, workingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, orders(tree, tc.level))
			gapFree(t, tree)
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
			ax := newAsynx(t)
			tree := withThread(t, fixture(t, testSpace), "t-b", folder.Placement{Folder: "u-a"})
			seed(t, ax, withThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

			moved, err := send(t, ax, command.PlaceThread(testSpace, "t-sub", tc.at, workingSet{}))

			require.NoError(t, err)
			got, placed := moved.Placement("t-sub")
			assert.True(t, placed)
			assert.Equal(t, tc.want, got)
			gapFree(t, moved)
		})
	}
}

func TestPlaceThread_IdenticalCallsLeaveOneRow(t *testing.T) {
	ax := seededTree(t)
	at := folder.Placement{Folder: "u-b", Order: 0}

	first, err := send(t, ax, command.PlaceThread(testSpace, "t-new", at, workingSet{}))
	require.NoError(t, err)
	_, err = send(t, ax, command.PlaceThread(testSpace, "t-new", at, workingSet{}))

	require.ErrorIs(t, err, command.ErrUnchanged)
	assert.Contains(t, first.Placements(), domain.ThreadID("t-new"))
}

func TestPlaceThread_ToTheSamePlacementLeavesTheTreeUnchanged(t *testing.T) {
	ax := newAsynx(t)
	tree := withThread(t, fixture(t, testSpace), "t-b", folder.Placement{Folder: "u-a"})
	seed(t, ax, withThread(t, tree, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}))

	_, err := send(t, ax, command.PlaceThread(testSpace, "t-sub", folder.Placement{Folder: "u-a", ParentThread: "t-a"}, workingSet{}))

	require.ErrorIs(t, err, command.ErrUnchanged)
}

func TestPlaceThread_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      domain.ThreadID
		at      folder.Placement
		working workingSet
		code    problem.Code
	}{
		{"no thread id", "", folder.Placement{}, workingSet{}, problem.InvalidArgument},
		{"unknown folder", "t-new", folder.Placement{Folder: "nowhere"}, workingSet{}, problem.NotFound},
		{"unknown parent thread", "t-new", folder.Placement{ParentThread: "nowhere"}, workingSet{}, problem.NotFound},
		{"thread as folder", "t-new", folder.Placement{Folder: "t-a"}, workingSet{}, problem.TreeNotAContainer},
		{"working thread moves", "t-a", folder.Placement{Folder: "u-b"}, workingSet{"t-a": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			_, err := send(t, ax, command.PlaceThread(testSpace, tc.id, tc.at, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func TestPlaceThread_StartsFromAnEmptySpace(t *testing.T) {
	ax := newAsynx(t)

	tree, err := send(t, ax, command.PlaceThread(testSpace, "t-1", folder.Placement{}, workingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"t-1"}, orders(tree, noParent))
}
