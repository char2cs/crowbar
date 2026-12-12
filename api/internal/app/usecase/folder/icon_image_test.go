package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIcon(t *testing.T) {
	tests := []struct {
		name      string
		space     string
		id        string
		images    map[string][]byte
		wantImage []byte
		wantErr   error
	}{
		{name: "image of the folder", space: spaceID, id: "repo", images: map[string][]byte{"repo": []byte("png")}, wantImage: []byte("png")},
		{name: "folder without an image", space: spaceID, id: "repo", wantErr: problem.ErrNotFound},
		{name: "space required", id: "repo", wantErr: usecase.ErrSpaceRequired},
		{name: "id required", space: spaceID, wantErr: usecase.ErrIDRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{ownedFolder()}, nil)
			w.repo.images = tt.images

			got, err := w.usecase().Reader.Icon(context.Background(), tt.space, tt.id)

			expect(t, err, tt.wantErr)
			assert.Equal(t, tt.wantImage, got)
		})
	}
}
