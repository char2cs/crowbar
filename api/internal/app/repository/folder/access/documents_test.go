package access_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/access"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

var _ document.Folders = (*access.Documents)(nil)

func TestDocumentFolders_Place(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		want    domainfolder.DocumentPlace
		wantErr error
	}{
		{"inside an owned folder", "t1", domainfolder.DocumentPlace{Root: fixture.RepoPath, Owner: fixture.Extension, FolderKey: "repo-key"}, nil},
		{"in a user folder with no path above", "t3", domainfolder.DocumentPlace{Root: fixture.SpaceRoot}, nil},
		{"a thread nobody placed", "ghost", domainfolder.DocumentPlace{}, folder.ErrUnknownThread},
	}
	documents := access.NewDocuments(fixture.Seeded(t), fixture.Roots{fixture.Space: fixture.SpaceRoot})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := documents.Place(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
