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
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.ThreadFolders = (*agent.Folders)(nil)

func TestThreadFolders_FolderOf(t *testing.T) {
	tests := []struct {
		name   string
		thread domainthread.ID
		want   string
	}{
		{"a thread in a folder", "t1", fixture.InsideRepo},
		{"a sub-thread in its parent's folder", "t2", fixture.InsideRepo},
		{"a thread in another folder", "t3", fixture.Loose},
		{"a thread with no placement", "ghost", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewFolders(fixture.Seeded(t)).FolderOf(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestThreadFolders_ThreadsIn(t *testing.T) {
	tests := []struct {
		name    string
		owner   domainextension.ID
		key     domainfolder.Key
		want    []domainthread.ID
		wantErr error
	}{
		{"an owned folder's threads in order", fixture.Extension, fixture.RepoKey, []domainthread.ID{"t7", "t8"}, nil},
		{"an owned folder with none", fixture.Extension, "empty-key", nil, nil},
		{"another extension", "flow", fixture.RepoKey, nil, folder.ErrUnknownFolder},
		{"an unknown key", fixture.Extension, "ghost", nil, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := fixture.Seeded(t)
			fixture.Upsert(t, repo, "empty")
			require.NoError(t, repo.Place(ctx, fixture.Space, "t8", domainfolder.Placement{Folder: "repo", Order: 1}, fixture.Idle{}))
			require.NoError(t, repo.Place(ctx, fixture.Space, "t7", domainfolder.Placement{Folder: "repo"}, fixture.Idle{}))

			got, err := agent.NewFolders(repo).ThreadsIn(ctx, tc.owner, fixture.Space, tc.key)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
