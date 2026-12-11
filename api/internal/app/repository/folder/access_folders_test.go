package folder_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

var (
	_ file.Folders   = (*folder.AccessFolders)(nil)
	_ search.Folders = (*folder.AccessFolders)(nil)
)

const spaceRoot = "/work"

var errSpaceGone = errors.New("space is gone")

type fakeRoots map[string]string

func (f fakeRoots) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	root, found := f[id]
	if !found {
		return domainspace.Space{}, errSpaceGone
	}
	return domainspace.Space{ID: id, Root: root}, nil
}

func TestAccessFolders_Place(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    domainfolder.Place
		wantErr error
	}{
		{"inside an owned folder", "t1", domainfolder.Place{Root: repoPath, Space: space, Owner: extension, FolderKey: "repo-key"}, nil},
		{"in a user folder with no path above", "t3", domainfolder.Place{Root: spaceRoot, Space: space}, nil},
		{"a thread nobody placed", "ghost", domainfolder.Place{}, folder.ErrUnknownThread},
	}
	access := folder.NewAccessFolders(seeded(t), fakeRoots{space: spaceRoot})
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
		want    domainfolder.Place
		wantErr error
	}{
		{"a known space", space, domainfolder.Place{Root: spaceRoot, Space: space}, nil},
		{"an unknown space", other, domainfolder.Place{}, errSpaceGone},
	}
	access := folder.NewAccessFolders(seeded(t), fakeRoots{space: spaceRoot})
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
	repo := seeded(t)
	_, err := repo.SetIgnorePatterns(ctx, folder.IgnoreSet{
		Space:    space,
		Owner:    owner(t),
		ID:       "repo",
		Patterns: []string{"build/", "*.log"},
		Paths:    allowed{repoPath: true},
	})
	require.NoError(t, err)
	tests := []struct {
		name  string
		space string
		want  []domainfolder.IgnoreSource
	}{
		{"a space with patterns", space, []domainfolder.IgnoreSource{{Base: repoPath, Lines: []string{"build/", "*.log"}}}},
		{"a space with none", other, nil},
	}
	access := folder.NewAccessFolders(repo, fakeRoots{})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := access.IgnoreSources(ctx, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
