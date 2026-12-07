package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRemoveFolder_PromotesChildrenIntoItsSlot(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		wantParent string
		want       []string
	}{
		{"a user folder in an owned folder", "u-in", "repo", []string{"wt-a", "wt-b", "t-in"}},
		{"a user folder at space level", "u-ideas", noParent, []string{"u-deep", "t-ideas", "repo", "repo2", "t-notes"}},
		{"an owned folder's threads", "wt-a", "repo", []string{"t-a", "wt-b", "u-in"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).RemoveFolder(tc.id, workingSet{})

			require.NoError(t, err)
			_, stillThere := got.Folder(tc.id)
			assert.False(t, stillThere)
			assert.Equal(t, tc.want, ids(got.Children(tc.wantParent)))
			requireDense(t, got, tc.wantParent)
		})
	}
}

func TestRemoveFolder_ChildrenFollowTheirNewParent(t *testing.T) {
	got, err := fixture(t).RemoveFolder("wt-a", workingSet{})

	require.NoError(t, err)
	promoted, _ := got.Placement("t-a")
	nested, _ := got.Placement("t-a-sub")
	assert.Equal(t, "repo", promoted.Folder)
	assert.Equal(t, "repo", nested.Folder)
	assert.Equal(t, []string{"t-a-sub"}, ids(got.Children("t-a")))
}

func TestRemoveFolder_ReparentsChildFolders(t *testing.T) {
	got, err := fixture(t).RemoveFolder("u-ideas", workingSet{})

	require.NoError(t, err)
	child, _ := got.Folder("u-deep")
	assert.Empty(t, child.Parent)
}

func TestRemoveFolder_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		working workingSet
		wantErr problem.Code
	}{
		{"unknown folder", "nowhere", workingSet{}, problem.NotFound},
		{"a working thread inside", "wt-a", workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
		{"a working thread deeper", "repo", workingSet{"t-a": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).RemoveFolder(tc.id, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestRemoveThread_TakesItsSubThreads(t *testing.T) {
	got, gone, err := fixture(t).RemoveThread("t-a", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []domain.ThreadID{"t-a", "t-a-sub"}, gone)
	assert.Empty(t, got.Children("wt-a"))
	_, stillThere := got.Placement("t-a-sub")
	assert.False(t, stillThere)
}

func TestRemoveThread_RenumbersItsLevel(t *testing.T) {
	got, gone, err := fixture(t).RemoveThread("t-ideas", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []domain.ThreadID{"t-ideas"}, gone)
	assert.Equal(t, []string{"u-deep"}, ids(got.Children("u-ideas")))
	requireDense(t, got, "u-ideas")
}

func TestRemoveThread_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      domain.ThreadID
		working workingSet
		wantErr problem.Code
	}{
		{"unknown thread", "nowhere", workingSet{}, problem.NotFound},
		{"itself working", "t-a", workingSet{"t-a": true}, problem.TreeSubtreeWorking},
		{"a sub-thread working", "t-a", workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := fixture(t).RemoveThread(tc.id, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}
