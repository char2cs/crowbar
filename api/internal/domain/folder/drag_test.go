package folder_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDrag_Allowed(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"user folder to space level, nothing owned around it", "u-deep", noParent},
		{"user folder reordered in its own owned folder", "u-in", "repo"},
		{"owned root to space level", "repo", noParent},
		{"owned root into a user folder outside any owned folder", "repo", "u-ideas"},
		{"owned non-root into a sibling of its owner", "wt-a", "wt-b"},
		{"owned non-root into a user folder inside its root", "wt-a", "u-in"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveFolder(tc.id, tc.parent, 0, workingSet{})

			require.NoError(t, err)
		})
	}
}

func TestDrag_Refused(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"user folder into an owned folder", "u-ideas", "wt-a"},
		{"user folder out of an owned folder", "u-in", noParent},
		{"user folder from one owned folder to another", "u-in", "wt-a"},
		{"user folder into another owner's folder", "u-in", "repo2"},
		{"owned root into another owner's folder", "repo", "repo2"},
		{"owned root into another owner's child", "repo", "run-1"},
		{"owned root into a user folder inside an owned folder", "repo2", "u-in"},
		{"owned non-root to space level", "wt-a", noParent},
		{"owned non-root into another owner's folder", "wt-a", "repo2"},
		{"owned non-root into a user folder outside its root", "wt-a", "u-ideas"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveFolder(tc.id, tc.parent, 0, workingSet{})

			requireCode(t, problem.TreeCrossContext, err)
		})
	}
}

func TestDrag_AnOwnedFolderMayEnterAnotherRootOfItsOwner(t *testing.T) {
	tree := withFolder(t, fixture(t), "repo3", noParent, gitOwner)

	_, err := tree.MoveFolder("wt-a", "repo3", 0, workingSet{})

	require.NoError(t, err)
}

func TestDrag_AUserFolderMovesBetweenUserFolders(t *testing.T) {
	tree := withFolder(t, fixture(t), "u-top", noParent, userOwner)

	_, err := tree.MoveFolder("u-deep", "u-top", 0, workingSet{})

	require.NoError(t, err)
}
