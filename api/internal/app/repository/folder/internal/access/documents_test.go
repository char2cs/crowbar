package access_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/access"
	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

var _ document.Folders = (*access.Documents)(nil)

func TestDocumentFolders_Place(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    place.Document
		wantErr error
	}{
		{"inside an owned folder", "t1", place.Document{Root: RepoPath, Owner: Extension, FolderKey: "repo-key"}, nil},
		{"in a user folder with no path above", "t3", place.Document{Root: SpaceRoot}, nil},
		{"a thread nobody placed", "ghost", place.Document{}, folder.ErrUnknownThread},
	}
	documents := Seeded(t, Roots{Space: SpaceRoot}).Access.Documents
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := documents.Place(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDocuments_RowPlace(t *testing.T) {
	dir := t.TempDir()
	documents := Seeded(t, Roots{Space: dir}).Access.Documents

	got, err := documents.RowPlace(context.Background(), Loose)
	require.NoError(t, err)
	_, gone := documents.RowPlace(context.Background(), InsideRepo)

	assert.Equal(t, place.Document{Root: dir}, got)
	require.ErrorIs(t, gone, access.ErrDirectoryGone)
}
