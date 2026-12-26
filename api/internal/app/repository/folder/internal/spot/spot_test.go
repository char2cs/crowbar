package spot_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestSpot_ThreadsTakeTheNearestPathAboveThenTheSpaceRoot(t *testing.T) {
	tests := []struct {
		name   string
		thread domainthread.ID
		root   string
		owner  string
		key    string
	}{
		{"an owned folder's path and owner", "t1", RepoPath, Extension, RepoKey},
		{"a folder with no path above and no owner", "t3", SpaceRoot, "", ""},
	}
	places := spot.New(seededLookup(t), Roots{Space: SpaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := places.Of(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.root, got.Root)
			assert.Equal(t, tc.owner, got.Owner)
			assert.Equal(t, tc.key, got.OwnerKey)
		})
	}
}

func TestSpot_ASpaceTheRootsCannotNameFailsThePlace(t *testing.T) {
	places := spot.New(seededLookup(t), Roots{})

	_, err := places.Of(context.Background(), "t3")

	require.ErrorIs(t, err, ErrSpaceGone)
}

func seededLookup(
	t *testing.T,
) store.Lookup {
	t.Helper()
	_, db := Seeded(t, Roots{})
	rows, err := store.New(context.Background(), db)
	require.NoError(t, err)
	return store.NewLookup(rows)
}
