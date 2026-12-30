package access_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/access"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	domainignore "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

var _ search.Folders = (*access.Folders)(nil)

func _(
	folders *access.Folders,
) {
	file.New(folders, nil, nil, nil, nil, nil)
}

func TestAccessFolders_Place(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    place.Place
		wantErr error
	}{
		{"inside an owned folder", "t1", place.Place{Root: RepoPath, Space: Space, Owner: Extension, FolderKey: "repo-key"}, nil},
		{"in a user folder with no path above", "t3", place.Place{Root: SpaceRoot, Space: Space}, nil},
		{"a thread nobody placed", "ghost", place.Place{}, folder.ErrUnknownThread},
	}
	folders := Seeded(t, Roots{Space: SpaceRoot}).Access.Folders
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folders.Place(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAccessFolders_SpacePlace(t *testing.T) {
	tests := []struct {
		name    string
		space   string
		want    place.Place
		wantErr error
	}{
		{"a known space", Space, place.Place{Root: SpaceRoot, Space: Space}, nil},
		{"an unknown space", Other, place.Place{}, ErrSpaceGone},
	}
	folders := Seeded(t, Roots{Space: SpaceRoot}).Access.Folders
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folders.SpacePlace(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAccessFolders_IgnoreSources(t *testing.T) {
	ctx := context.Background()
	repo := Seeded(t, Roots{})
	_, err := repo.SetIgnorePatterns(ctx, ignore.Set{
		Space:    Space,
		Owner:    Owner(t),
		ID:       "repo",
		Patterns: []string{"build/", "*.log"},
		Paths:    Allowed{RepoPath: true},
	})
	require.NoError(t, err)
	tests := []struct {
		name  string
		space string
		want  []domainignore.Source
	}{
		{"a Space with patterns", Space, []domainignore.Source{{Base: RepoPath, Lines: []string{"build/", "*.log"}}}},
		{"a Space with none", Other, nil},
	}
	folders := repo.Access.Folders
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folders.IgnoreSources(ctx, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestFolders_RowPlace(t *testing.T) {
	dir := t.TempDir()
	folders := Seeded(t, Roots{Space: dir}).Access.Folders

	got, err := folders.RowPlace(context.Background(), Loose)
	require.NoError(t, err)
	_, gone := folders.RowPlace(context.Background(), InsideRepo)

	assert.Equal(t, place.Place{Root: dir, Space: Space}, got)
	require.ErrorIs(t, gone, access.ErrDirectoryGone)
}
