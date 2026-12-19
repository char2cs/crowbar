package folder_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.ThreadFolders = (*folder.ThreadFolders)(nil)

func TestThreadFolders_FolderOf(t *testing.T) {
	tests := []struct {
		name   string
		thread thread.ID
		want   string
	}{
		{"a thread in a folder", "t1", insideRepo},
		{"a sub-thread in its parent's folder", "t2", insideRepo},
		{"a thread in another folder", "t3", loose},
		{"a thread with no placement", "ghost", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewThreadFolders(seeded(t)).FolderOf(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestThreadFolders_ThreadsIn(t *testing.T) {
	tests := []struct {
		name    string
		owner   extension.ID
		key     domainfolder.Key
		want    []thread.ID
		wantErr error
	}{
		{"an owned folder's threads in order", extensionName, repoKey, []thread.ID{"t7", "t8"}, nil},
		{"an owned folder with none", extensionName, "empty-key", nil, nil},
		{"another extension", "flow", repoKey, nil, folder.ErrUnknownFolder},
		{"an unknown key", extensionName, "ghost", nil, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := seeded(t)
			upsert(t, repo, "empty")
			require.NoError(t, repo.Place(ctx, space, "t8", domainfolder.Placement{Folder: "repo", Order: 1}, idle{}))
			require.NoError(t, repo.Place(ctx, space, "t7", domainfolder.Placement{Folder: "repo"}, idle{}))

			got, err := folder.NewThreadFolders(repo).ThreadsIn(ctx, tc.owner, space, tc.key)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
