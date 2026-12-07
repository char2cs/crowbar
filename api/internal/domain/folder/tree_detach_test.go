package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDetach(t *testing.T) {
	tree := fixture(t)
	before, _ := tree.Folder("wt-a")

	got, err := tree.Detach("wt-a")

	require.NoError(t, err)
	stored, _ := got.Folder("wt-a")
	assert.True(t, stored.Detached)
	assert.Equal(t, before.Rev+1, stored.Rev)
	assert.Equal(t, before.Parent, stored.Parent, "parent ids stay")
	placed, _ := got.Placement("t-a")
	assert.Equal(t, "wt-a", placed.Folder, "children stay where they are")
	assert.False(t, before.Detached, "the receiver is not changed")
}

func TestDetach_TwiceChangesNothingMore(t *testing.T) {
	once, err := fixture(t).Detach("wt-a")
	require.NoError(t, err)

	twice, err := once.Detach("wt-a")

	require.NoError(t, err)
	first, _ := once.Folder("wt-a")
	second, _ := twice.Folder("wt-a")
	assert.Equal(t, first.Rev, second.Rev)
}

func TestDetach_Refused(t *testing.T) {
	busy := applied(t, fixture(t), "wt-a", func(u *folder.Update) { u.State = folder.Busy("op-1") })
	failed := applied(t, fixture(t), "wt-a", func(u *folder.Update) { u.State = folder.Failed("no git") })
	tests := []struct {
		name    string
		tree    folder.Tree
		id      string
		wantErr problem.Code
	}{
		{"a busy folder", busy, "wt-a", problem.Conflict},
		{"a failed folder", failed, "wt-a", problem.Conflict},
		{"an unknown folder", fixture(t), "nowhere", problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.tree.Detach(tc.id)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestDetachOwnedBy_DetachesEveryStateOfOneOwner(t *testing.T) {
	tree := applied(t, fixture(t), "wt-a", func(u *folder.Update) { u.State = folder.Failed("no git") })

	got, err := tree.DetachOwnedBy(owner(t, gitOwner))

	require.NoError(t, err)
	for id, want := range map[string]bool{"repo": true, "wt-a": true, "wt-b": true, "repo2": false, "run-1": false, "u-in": false} {
		stored, _ := got.Folder(id)
		assert.Equal(t, want, stored.Detached, id)
	}
}

func TestDetachOwnedBy_RefusesTheUser(t *testing.T) {
	_, err := fixture(t).DetachOwnedBy(folder.UserOwner())

	requireCode(t, problem.Forbidden, err)
}

func TestDrawnParent(t *testing.T) {
	detached, err := fixture(t).Detach("wt-a")
	require.NoError(t, err)
	tests := []struct {
		name   string
		parent string
		want   string
	}{
		{"a detached folder draws its children at space level", "wt-a", ""},
		{"a drawn folder stays", "wt-b", "wt-b"},
		{"space level stays", "", ""},
		{"a thread stays", "t-a", "t-a"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, detached.DrawnParent(tc.parent))
		})
	}
}
