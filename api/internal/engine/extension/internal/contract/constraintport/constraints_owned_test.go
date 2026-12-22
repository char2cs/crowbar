package constraintport_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
)

type ownedLister struct {
	asked []string
}

func (l *ownedLister) List(
	_ context.Context,
	owner extension.ID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	l.asked = append(l.asked, owner.String()+"@"+spaceID)
	return []folder.Folder{{ID: "repo-1"}}, nil
}

func TestOwnedFolderAsksTheOwnersFoldersInTheSpace(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "an owned folder", id: "repo-1"},
		{name: "an unknown folder", id: "nope", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folders := &ownedLister{}

			found, err := constraintport.OwnedFolder(context.Background(), folders, "git", "space-1", tt.id)

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, !tt.wantErr, found.ID == tt.id)
			require.Equal(t, []string{"git@space-1"}, folders.asked)
		})
	}
}
