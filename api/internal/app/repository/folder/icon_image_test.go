package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIcon_ServesTheStoredImageOfAnOwnedFolder(t *testing.T) {
	ctx := context.Background()
	repo := open(t)
	upsert(t, repo, space, "with-image", repoPath)
	upsert(t, repo, space, "without-image", repoPath)
	image := []byte("png bytes")
	_, err := repo.PutIcon(ctx, space, owner(t), "with-image", image)
	require.NoError(t, err)

	tests := []struct {
		name      string
		space     string
		id        string
		wantImage []byte
		wantErr   error
	}{
		{name: "folder with an image", space: space, id: "with-image", wantImage: image},
		{name: "folder without an image", space: space, id: "without-image", wantErr: problem.ErrNotFound},
		{name: "unknown folder", space: space, id: "missing", wantErr: problem.ErrNotFound},
		{name: "folder of another Space", space: other, id: "with-image", wantErr: problem.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.Icon(ctx, tt.space, tt.id)

			requireIconError(t, tt.wantErr, err)
			assert.Equal(t, tt.wantImage, got)
		})
	}
}

func requireIconError(
	t *testing.T,
	want error,
	got error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, got)
		return
	}
	require.ErrorIs(t, got, want)
}
