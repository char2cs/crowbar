package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

var (
	_ agentport.Placement      = (*folder.AgentPlacement)(nil)
	_ agentport.PlacementOwner = (*folder.AgentPlacement)(nil)
)

const (
	insideRepo = "u-in"
	loose      = "u-loose"
)

func seeded(
	t *testing.T,
) *folder.Repository {
	t.Helper()
	ctx := context.Background()
	repo := open(t)
	upsert(t, repo, space, "repo", repoPath)
	_, err := repo.Create(ctx, space, insideRepo, "repo", "In", 0)
	require.NoError(t, err)
	_, err = repo.Create(ctx, space, loose, noParent, "Loose", 1)
	require.NoError(t, err)
	require.NoError(t, repo.Place(ctx, space, "t1", domainfolder.Placement{Folder: insideRepo}, idle{}))
	require.NoError(t, repo.Place(ctx, space, "t2", domainfolder.Placement{Folder: insideRepo, ParentThread: "t1"}, idle{}))
	require.NoError(t, repo.Place(ctx, space, "t3", domainfolder.Placement{Folder: loose}, idle{}))
	return repo
}

func TestAgentPlacement_Place(t *testing.T) {
	tests := []struct {
		name      string
		thread    domain.ThreadID
		placement domainfolder.Placement
	}{
		{"a new thread under a folder", "t4", domainfolder.Placement{Folder: loose}},
		{"a new sub-thread under a thread", "t5", domainfolder.Placement{ParentThread: "t1"}},
		{"a placed thread moves to the top level", "t1", domainfolder.Placement{}},
		{"a new thread at the top level", "t6", domainfolder.Placement{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := seeded(t)

			err := folder.NewAgentPlacement(repo).Place(ctx, space, tc.thread, tc.placement)

			require.NoError(t, err)
			got, found, err := repo.Placement(ctx, space, tc.thread)
			require.NoError(t, err)
			assert.True(t, found)
			assert.Equal(t, tc.placement.Folder, got.Folder)
			assert.Equal(t, tc.placement.ParentThread, got.ParentThread)
		})
	}
}

func TestAgentPlacement_Path(t *testing.T) {
	tests := []struct {
		name    string
		folder  string
		want    string
		wantErr error
	}{
		{"an owned folder's own path", "repo", repoPath, nil},
		{"a user folder inside it takes the nearest path above", insideRepo, repoPath, nil},
		{"a folder with no path above", loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewAgentPlacement(seeded(t)).Path(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAgentPlacement_State(t *testing.T) {
	tests := []struct {
		name    string
		folder  string
		want    domainfolder.State
		wantErr error
	}{
		{"a ready folder", "repo", domainfolder.Ready(), nil},
		{"a user folder", loose, domainfolder.Ready(), nil},
		{"an unknown folder", "ghost", domainfolder.State{}, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewAgentPlacement(seeded(t)).State(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAgentPlacement_Owner(t *testing.T) {
	tests := []struct {
		name    string
		folder  string
		want    string
		wantErr error
	}{
		{"an extension's folder", "repo", extension, nil},
		{"a user folder", loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.NewAgentPlacement(seeded(t)).Owner(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
