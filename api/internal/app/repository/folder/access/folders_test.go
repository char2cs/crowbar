package access_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/access"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	domainignore "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

var (
	_ file.Folders   = (*access.Folders)(nil)
	_ search.Folders = (*access.Folders)(nil)
)

func TestAccessFolders_Place(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    place.Place
		wantErr error
	}{
		{"inside an owned folder", "t1", place.Place{Root: fixture.RepoPath, Space: fixture.Space, Owner: fixture.Extension, FolderKey: "repo-key"}, nil},
		{"in a user folder with no path above", "t3", place.Place{Root: fixture.SpaceRoot, Space: fixture.Space}, nil},
		{"a thread nobody placed", "ghost", place.Place{}, folder.ErrUnknownThread},
	}
	access := access.NewFolders(fixture.Seeded(t), fixture.Roots{fixture.Space: fixture.SpaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := access.Place(context.Background(), tc.thread)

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
		{"a known space", fixture.Space, place.Place{Root: fixture.SpaceRoot, Space: fixture.Space}, nil},
		{"an unknown space", fixture.Other, place.Place{}, fixture.ErrSpaceGone},
	}
	access := access.NewFolders(fixture.Seeded(t), fixture.Roots{fixture.Space: fixture.SpaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := access.SpacePlace(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAccessFolders_IgnoreSources(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Seeded(t)
	_, err := repo.SetIgnorePatterns(ctx, ignore.IgnoreSet{
		Space:    fixture.Space,
		Owner:    fixture.Owner(t),
		ID:       "repo",
		Patterns: []string{"build/", "*.log"},
		Paths:    fixture.Allowed{fixture.RepoPath: true},
	})
	require.NoError(t, err)
	tests := []struct {
		name  string
		space string
		want  []domainignore.Source
	}{
		{"a fixture.Space with patterns", fixture.Space, []domainignore.Source{{Base: fixture.RepoPath, Lines: []string{"build/", "*.log"}}}},
		{"a fixture.Space with none", fixture.Other, nil},
	}
	access := access.NewFolders(repo, fixture.Roots{})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := access.IgnoreSources(ctx, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
