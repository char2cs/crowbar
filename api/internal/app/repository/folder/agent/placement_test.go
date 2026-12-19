package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	_ agentport.Placement      = (*agent.Placement)(nil)
	_ agentport.PlacementOwner = (*agent.Placement)(nil)
)

func TestAgentPlacement_Place(t *testing.T) {
	tests := []struct {
		name      string
		thread    domainthread.ID
		placement domainfolder.Placement
	}{
		{"a new thread under a folder", "t4", domainfolder.Placement{Folder: fixture.Loose}},
		{"a new sub-thread under a thread", "t5", domainfolder.Placement{ParentThread: "t1"}},
		{"a placed thread moves to the top level", "t1", domainfolder.Placement{}},
		{"a new thread at the top level", "t6", domainfolder.Placement{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := fixture.Seeded(t)

			err := agent.NewPlacement(repo).Place(ctx, fixture.Space, tc.thread, tc.placement)

			require.NoError(t, err)
			got, found, err := repo.Placement(ctx, fixture.Space, tc.thread)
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
		{"an owned folder's own path", "repo", fixture.RepoPath, nil},
		{"a user folder inside it takes the nearest path above", fixture.InsideRepo, fixture.RepoPath, nil},
		{"a folder with no path above", fixture.Loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewPlacement(fixture.Seeded(t)).Path(context.Background(), tc.folder)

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
		{"a user folder", fixture.Loose, domainfolder.Ready(), nil},
		{"an unknown folder", "ghost", domainfolder.State{}, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewPlacement(fixture.Seeded(t)).State(context.Background(), tc.folder)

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
		{"an fixture.Extension's folder", "repo", fixture.Extension, nil},
		{"a user folder", fixture.Loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := agent.NewPlacement(fixture.Seeded(t)).Owner(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestIdle_NoThreadHoldsAMoveBack(t *testing.T) {
	ctx := context.Background()
	repo := fixture.Seeded(t)

	err := agent.NewPlacement(repo).Place(ctx, fixture.Space, "t1", domainfolder.Placement{Folder: fixture.Loose})

	require.NoError(t, err)
	parent, found, err := repo.Placement(ctx, fixture.Space, "t1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, fixture.Loose, parent.Folder)
	child, found, err := repo.Placement(ctx, fixture.Space, "t2")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "t1", child.ParentThread.String())
}
