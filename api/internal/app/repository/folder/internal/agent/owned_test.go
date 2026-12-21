package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/agent"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainowned "github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.OwnedFolders = (*agent.Owned)(nil)

func TestOwnedFolders_FolderID(t *testing.T) {
	tests := []struct {
		name    string
		owner   domainextension.ID
		space   string
		key     domainfolder.Key
		want    string
		wantErr error
	}{
		{"the owner's folder by key", Extension, Space, RepoKey, "repo", nil},
		{"another extension", "flow", Space, RepoKey, "", folder.ErrUnknownFolder},
		{"an unknown key", Extension, Space, "ghost", "", folder.ErrUnknownFolder},
		{"a user folder has no owner key", Extension, Space, Loose, "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Owned.FolderID(context.Background(), tc.owner, tc.space, tc.key)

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
		{"an existing folder keeps its id", RepoKey, "repo"},
		{"a key its owner will create gets the reserved id", "ghost", domainowned.ReservedID(domainfolder.ExtensionOwner(Extension), Space, "ghost")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Owned.TargetID(context.Background(), Extension, Space, tc.key)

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
		{"an owned folder", "repo", RepoKey, nil},
		{"a user folder has no key", Loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Owned.KeyOf(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
