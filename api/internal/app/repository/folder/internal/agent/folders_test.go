package agent_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/agent"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

var _ placement.Threads = (*agent.Folders)(nil)

func TestThreadFolders_FolderOf(t *testing.T) {
	tests := []struct {
		name   string
		thread domainthread.ID
		want   string
	}{
		{"a thread in a folder", "t1", InsideRepo},
		{"a sub-thread in its parent's folder", "t2", InsideRepo},
		{"a thread in another folder", "t3", Loose},
		{"a thread with no placement", "ghost", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Folders.FolderOf(context.Background(), tc.thread)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestThreadFolders_FoldersInSayWhatFolderOfSaysOfEachThread(t *testing.T) {
	folders := Seeded(t, Roots{}).Agent.Folders

	got, err := folders.FoldersIn(t.Context(), Space)

	require.NoError(t, err)
	assert.Contains(t, got, domainthread.ID("t3"))
	for id, held := range got {
		want, err := folders.FolderOf(t.Context(), id)
		require.NoError(t, err)
		assert.Equal(t, want, held, id)
	}
}

func TestThreadFolders_OwnerOf(t *testing.T) {
	tests := []struct {
		name   string
		thread domainthread.ID
		want   domainextension.ID
	}{
		{"a thread in an owned folder", "t1", Extension},
		{"a thread outside every owned folder", "t3", ""},
		{"a thread with no placement", "ghost", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Folders.OwnerOf(context.Background(), tc.thread)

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
		{"an owned folder's threads in order", Extension, RepoKey, []domainthread.ID{"t7", "t8"}, nil},
		{"an owned folder with none", Extension, "empty-key", nil, nil},
		{"another extension", "flow", RepoKey, nil, folder.ErrUnknownFolder},
		{"an unknown key", Extension, "ghost", nil, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := Seeded(t, Roots{})
			Upsert(t, repo, "empty")
			require.NoError(t, repo.Place(ctx, Space, "t8", domainfolder.Placement{Folder: "repo", Order: 1}, Idle{}))
			require.NoError(t, repo.Place(ctx, Space, "t7", domainfolder.Placement{Folder: "repo"}, Idle{}))

			got, err := repo.Agent.Folders.ThreadsIn(ctx, tc.owner, Space, tc.key)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func BenchmarkFolderOfInABusySpace(b *testing.B) {
	ctx := context.Background()
	repo := Seeded(b, Roots{Space: SpaceRoot})
	for index := range 500 {
		id := domainthread.ID(fmt.Sprintf("busy-%d", index))
		require.NoError(b, repo.Place(ctx, Space, id, domainfolder.Placement{Folder: Loose}, Idle{}))
	}
	b.ReportAllocs()
	for b.Loop() {
		folderID, err := repo.Agent.Folders.FolderOf(ctx, "t1")
		require.NoError(b, err)
		require.Equal(b, InsideRepo, folderID)
	}
}
