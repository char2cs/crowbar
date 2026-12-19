package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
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
		{"the owner's folder by key", fixture.Extension, fixture.Space, fixture.RepoKey, "repo", nil},
		{"another extension", "flow", fixture.Space, fixture.RepoKey, "", folder.ErrUnknownFolder},
		{"an unknown key", fixture.Extension, fixture.Space, "ghost", "", folder.ErrUnknownFolder},
		{"a user folder has no owner key", fixture.Extension, fixture.Space, fixture.Loose, "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewOwned(fixture.Seeded(t)).FolderID(context.Background(), tc.owner, tc.space, tc.key)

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
		{"an existing folder keeps its id", fixture.RepoKey, "repo"},
		{"a key its owner will create gets the reserved id", "ghost", domainowned.ReservedID(domainfolder.ExtensionOwner(fixture.Extension), fixture.Space, "ghost")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewOwned(fixture.Seeded(t)).TargetID(context.Background(), fixture.Extension, fixture.Space, tc.key)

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
		{"an owned folder", "repo", fixture.RepoKey, nil},
		{"a user folder has no key", fixture.Loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewOwned(fixture.Seeded(t)).KeyOf(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
