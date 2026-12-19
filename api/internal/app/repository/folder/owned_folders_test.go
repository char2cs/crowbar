package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.OwnedFolders = (*folder.OwnedFolders)(nil)

func TestOwnedFolders_FolderID(t *testing.T) {
	tests := []struct {
		name    string
		owner   extension.ID
		space   string
		key     domainfolder.Key
		want    string
		wantErr error
	}{
		{"the owner's folder by key", extensionName, space, repoKey, "repo", nil},
		{"another extension", "flow", space, repoKey, "", folder.ErrUnknownFolder},
		{"an unknown key", extensionName, space, "ghost", "", folder.ErrUnknownFolder},
		{"a user folder has no owner key", extensionName, space, loose, "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewOwnedFolders(seeded(t)).FolderID(context.Background(), tc.owner, tc.space, tc.key)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnedFolders_TargetID(t *testing.T) {
	tests := []struct {
		name string
		key  domainfolder.Key
		want string
	}{
		{"an existing folder keeps its id", repoKey, "repo"},
		{"a key its owner will create gets the reserved id", "ghost", owned.ReservedID(domainfolder.ExtensionOwner(extensionName), space, "ghost")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewOwnedFolders(seeded(t)).TargetID(context.Background(), extensionName, space, tc.key)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnedFolders_KeyOf(t *testing.T) {
	tests := []struct {
		name    string
		folder  string
		want    domainfolder.Key
		wantErr error
	}{
		{"an owned folder", "repo", repoKey, nil},
		{"a user folder has no key", loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewOwnedFolders(seeded(t)).KeyOf(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
