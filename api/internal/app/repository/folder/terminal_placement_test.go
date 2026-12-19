package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

var _ terminal.Placement = (*folder.TerminalPlacement)(nil)

func TestTerminalPlacement_ThreadPlace(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    place.Terminal
		wantErr error
	}{
		{"inside an owned folder", "t1", place.Terminal{SpaceID: space, FolderID: insideRepo, Cwd: repoPath}, nil},
		{"in a user folder with no path above", "t3", place.Terminal{SpaceID: space, FolderID: loose, Cwd: spaceRoot}, nil},
		{"a thread nobody placed", "ghost", place.Terminal{}, folder.ErrUnknownThread},
	}
	placement := folder.NewTerminalPlacement(seeded(t), fakeRoots{space: spaceRoot})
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
		{"a known space", space, spaceRoot, nil},
		{"an unknown space", other, "", errSpaceGone},
	}
	placement := folder.NewTerminalPlacement(seeded(t), fakeRoots{space: spaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := placement.SpaceRoot(context.Background(), tc.space)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
