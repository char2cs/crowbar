package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestLookup_PlacementNamesItsSpaceFromWhatItHolds(t *testing.T) {
	tests := []struct {
		name      string
		thread    domain.ThreadID
		placement domainfolder.Placement
		wantErr   error
	}{
		{"a placed thread", "t1", domainfolder.Placement{}, nil},
		{"a new thread under a folder", "n0", domainfolder.Placement{Folder: loose}, nil},
		{"a new thread under a thread", "n1", domainfolder.Placement{ParentThread: "t1"}, nil},
		{"a new thread with no folder and no parent", "n2", domainfolder.Placement{}, folder.ErrNoSpace},
		{"a new thread under an unknown folder", "n3", domainfolder.Placement{Folder: "ghost"}, folder.ErrUnknownFolder},
		{"a new thread under an unknown thread", "n4", domainfolder.Placement{ParentThread: "ghost"}, folder.ErrUnknownThread},
	}
	placement := folder.NewAgentPlacement(seeded(t))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := placement.Place(context.Background(), tc.thread, tc.placement)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestLookup_ThreadsAreFoundInTheirOwnSpace(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		wantErr error
	}{
		{"a placed thread", "t1", nil},
		{"an unplaced thread", "ghost", folder.ErrUnknownThread},
	}
	roots := fakeRoots{space: spaceRoot}
	documents := folder.NewDocumentFolders(seeded(t), roots)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := documents.Place(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
