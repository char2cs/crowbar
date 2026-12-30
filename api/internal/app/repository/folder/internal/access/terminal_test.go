package access_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/access"
	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var _ terminal.Placement = (*access.Terminal)(nil)

func TestTerminalPlacement_ThreadPlace(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    place.Terminal
		wantErr error
	}{
		{"inside an owned folder", "t1", place.Terminal{SpaceID: Space, FolderID: InsideRepo, Cwd: RepoPath}, nil},
		{"in a user folder with no path above", "t3", place.Terminal{SpaceID: Space, FolderID: Loose, Cwd: SpaceRoot}, nil},
		{"a thread nobody placed", "ghost", place.Terminal{}, folder.ErrUnknownThread},
	}
	placement := Seeded(t, Roots{Space: SpaceRoot}).Access.Terminal
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := placement.ThreadPlace(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTerminalPlacement_SpaceRoot(t *testing.T) {
	tests := []struct {
		name    string
		space   string
		want    string
		wantErr error
	}{
		{"a known space", Space, SpaceRoot, nil},
		{"an unknown space", Other, "", ErrSpaceGone},
	}
	placement := Seeded(t, Roots{Space: SpaceRoot}).Access.Terminal
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := placement.SpaceRoot(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTerminalPlacement_RowPlace(t *testing.T) {
	dir := t.TempDir()
	repo := Seeded(t, Roots{Space: dir})
	placement := repo.Access.Terminal
	tests := []struct {
		name string
		row  string
		want place.Terminal
		err  error
	}{
		{"a row without a directory is in the Space's root", Loose, place.Terminal{SpaceID: Space, FolderID: Loose, Cwd: dir}, nil},
		{"a row whose directory is gone", InsideRepo, place.Terminal{}, access.ErrDirectoryGone},
		{"an unknown row", "ghost", place.Terminal{}, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := placement.RowPlace(context.Background(), tc.row)

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTerminalPlacement_RowSpaceNeedsNoDirectory(t *testing.T) {
	placement := Seeded(t, Roots{Space: SpaceRoot}).Access.Terminal

	space, err := placement.RowSpace(context.Background(), InsideRepo)

	require.NoError(t, err)
	assert.Equal(t, Space, space)
}

func TestTerminalPlacement_ADirectoryThatIsGoneIsSaidAndIsNotTakenAsNoRow(t *testing.T) {
	placement := Seeded(t, Roots{Space: SpaceRoot}).Access.Terminal

	_, err := placement.RowPlace(context.Background(), InsideRepo)

	require.ErrorContains(t, err, "The directory of this row is gone.")
	assert.NotEqual(t, problem.NotFound, problem.CodeOf(err))
}
