package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestMoveFolder_RenumbersBothLevelsDensely(t *testing.T) {
	tree := fixture(t)

	got, err := tree.MoveFolder("u-deep", noParent, 1, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"u-ideas", "u-deep", "repo", "repo2", "t-notes"}, ids(got.Children(noParent)))
	assert.Equal(t, []string{"t-ideas"}, ids(got.Children("u-ideas")))
	requireDense(t, got, noParent)
	requireDense(t, got, "u-ideas")
}

func TestMoveFolder_WithinOneLevelReorders(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  []string
	}{
		{"first", 0, []string{"u-in", "wt-a", "wt-b"}},
		{"middle", 1, []string{"wt-a", "u-in", "wt-b"}},
		{"past the end appends", 99, []string{"wt-a", "wt-b", "u-in"}},
		{"negative goes first", -3, []string{"u-in", "wt-a", "wt-b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).MoveFolder("u-in", "repo", tc.index, workingSet{})

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children("repo")))
		})
	}
}

func TestMoveFolder_RaisesTheMovedFoldersRevisionOnce(t *testing.T) {
	tree := fixture(t)
	before, _ := tree.Folder("u-deep")
	bystander, _ := tree.Folder("repo2")

	got, err := tree.MoveFolder("u-deep", noParent, 0, workingSet{})

	require.NoError(t, err)
	moved, _ := got.Folder("u-deep")
	same, _ := got.Folder("repo2")
	assert.Equal(t, before.Rev+1, moved.Rev)
	assert.Equal(t, bystander.Rev+1, same.Rev, "a shifted sibling is a write too")
	assert.Empty(t, moved.Parent)
}

func TestMoveFolder_NeverChangesTheReceiver(t *testing.T) {
	tree := fixture(t)
	before := tree.Folders()

	_, err := tree.MoveFolder("u-deep", noParent, 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, before, tree.Folders())
}

func TestMoveFolder_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		parent  string
		working workingSet
		wantErr problem.Code
	}{
		{"unknown folder", "nowhere", noParent, workingSet{}, problem.NotFound},
		{"unknown parent", "u-deep", "nowhere", workingSet{}, problem.NotFound},
		{"under itself", "u-ideas", "u-ideas", workingSet{}, problem.TreeCycle},
		{"under its own descendant", "u-ideas", "u-deep", workingSet{}, problem.TreeCycle},
		{"under a thread", "u-deep", "t-notes", workingSet{}, problem.TreeNotAContainer},
		{"a working thread inside", "wt-a", "repo", workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
		{"a working thread deeper", "repo", noParent, workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveFolder(tc.id, tc.parent, 0, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestMoveFolder_AWorkingThreadElsewhereDoesNotBlock(t *testing.T) {
	_, err := fixture(t).MoveFolder("u-deep", noParent, 0, workingSet{"t-a": true})

	require.NoError(t, err)
}

func TestMoveThread_Moves(t *testing.T) {
	tests := []struct {
		name       string
		id         domain.ThreadID
		to         folder.Placement
		index      int
		wantParent string
		want       []string
	}{
		{"into another folder", "t-a", folder.Placement{Folder: "wt-b"}, 0, "wt-b", []string{"t-a"}},
		{"under another thread", "t-notes", folder.Placement{Folder: "u-ideas", ParentThread: "t-ideas"}, 0, "t-ideas", []string{"t-notes"}},
		{"to space level at an index", "t-ideas", folder.Placement{}, 1, "", []string{"u-ideas", "t-ideas", "repo", "repo2", "t-notes"}},
		{"within its level", "t-ideas", folder.Placement{Folder: "u-ideas"}, 0, "u-ideas", []string{"t-ideas", "u-deep"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).MoveThread(tc.id, tc.to, tc.index, workingSet{})

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children(tc.wantParent)))
			requireDense(t, got, tc.wantParent)
		})
	}
}

func TestMoveThread_TakesItsSubThreadsAlong(t *testing.T) {
	got, err := fixture(t).MoveThread("t-a", folder.Placement{Folder: "wt-b"}, 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"t-a-sub"}, ids(got.Children("t-a")))
	assert.Empty(t, got.Children("wt-a"))
}

func TestMoveThread_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      domain.ThreadID
		to      folder.Placement
		working workingSet
		wantErr problem.Code
	}{
		{"unknown thread", "nowhere", folder.Placement{}, workingSet{}, problem.NotFound},
		{"unknown folder", "t-a", folder.Placement{Folder: "nowhere"}, workingSet{}, problem.NotFound},
		{"a thread named as folder", "t-a", folder.Placement{Folder: "t-notes"}, workingSet{}, problem.TreeNotAContainer},
		{"unknown parent thread", "t-a", folder.Placement{ParentThread: "nowhere"}, workingSet{}, problem.NotFound},
		{"under itself", "t-a", folder.Placement{Folder: "wt-a", ParentThread: "t-a"}, workingSet{}, problem.TreeCycle},
		{"under its own sub-thread", "t-a", folder.Placement{Folder: "wt-a", ParentThread: "t-a-sub"}, workingSet{}, problem.TreeCycle},
		{"itself working", "t-a-sub", folder.Placement{}, workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
		{"a sub-thread working", "t-a", folder.Placement{}, workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveThread(tc.id, tc.to, 0, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}
