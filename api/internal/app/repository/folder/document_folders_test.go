package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

var _ document.Folders = (*folder.DocumentFolders)(nil)

func TestDocumentFolders_Place(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    domainfolder.DocumentPlace
		wantErr error
	}{
		{"inside an owned folder", "t1", domainfolder.DocumentPlace{Root: repoPath, Owner: extension, FolderKey: "repo-key"}, nil},
		{"in a user folder with no path above", "t3", domainfolder.DocumentPlace{Root: spaceRoot}, nil},
		{"a thread nobody placed", "ghost", domainfolder.DocumentPlace{}, folder.ErrUnknownThread},
	}
	documents := folder.NewDocumentFolders(seeded(t), fakeRoots{space: spaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := documents.Place(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
