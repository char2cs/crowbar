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

func TestSpot_ARowIsWhereItsPathIsOrTheSpaceRoot(t *testing.T) {
	tests := []struct {
		name string
		row  string
		want spot.Placed
	}{
		{"an owned row's own path", "repo", spot.Placed{Space: Space, FolderID: "repo", Root: RepoPath, Owner: Extension, OwnerKey: RepoKey}},
		{"the path of the row above", InsideRepo, spot.Placed{Space: Space, FolderID: InsideRepo, Root: RepoPath, Owner: Extension, OwnerKey: RepoKey}},
		{"no path anywhere above", Loose, spot.Placed{Space: Space, FolderID: Loose, Root: SpaceRoot}},
	}
	places := spot.New(seededLookup(t), Roots{Space: SpaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := places.Row(context.Background(), tc.row)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSpot_ARowRefused(t *testing.T) {
	tests := []struct {
		name  string
		row   string
		roots Roots
		want  error
	}{
		{"an unknown row", "ghost", Roots{Space: SpaceRoot}, store.ErrUnknownFolder},
		{"a space the roots cannot name", Loose, Roots{}, ErrSpaceGone},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := spot.New(seededLookup(t), tc.roots).Row(context.Background(), tc.row)

			require.ErrorIs(t, err, tc.want)
		})
	}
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
