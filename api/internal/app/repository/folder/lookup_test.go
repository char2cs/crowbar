package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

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
