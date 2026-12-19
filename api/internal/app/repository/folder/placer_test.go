package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

func TestPlacer_ThreadsTakeTheNearestPathAboveThenTheSpaceRoot(t *testing.T) {
	tests := []struct {
		name   string
		thread string
		root   string
		owner  string
		key    string
	}{
		{"an owned folder's path and owner", "t1", repoPath, extensionName, repoKey},
		{"a folder with no path above and no owner", "t3", spaceRoot, "", ""},
	}
	places := folder.NewAccessFolders(seeded(t), fakeRoots{space: spaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := places.Place(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.root, got.Root)
			assert.Equal(t, tc.owner, got.Owner)
			assert.Equal(t, tc.key, got.FolderKey)
		})
	}
}

func TestPlacer_ASpaceTheRootsCannotNameFailsThePlace(t *testing.T) {
	places := folder.NewAccessFolders(seeded(t), fakeRoots{})

	_, err := places.Place(context.Background(), "t3")

	require.ErrorIs(t, err, errSpaceGone)
}
