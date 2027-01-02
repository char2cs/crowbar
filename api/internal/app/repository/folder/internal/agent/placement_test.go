package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/agent"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	placementport "github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

var (
	_ placementport.Placer = (*agent.Placement)(nil)
	_ placementport.Owner  = (*agent.Placement)(nil)
)

func TestAgentPlacement_Place(t *testing.T) {
	tests := []struct {
		name      string
		thread    domainthread.ID
		placement domainfolder.Placement
	}{
		{"a new thread under a folder", "t4", domainfolder.Placement{Folder: Loose}},
		{"a new sub-thread under a thread", "t5", domainfolder.Placement{ParentThread: "t1"}},
		{"a placed thread moves to the top level", "t1", domainfolder.Placement{}},
		{"a new thread at the top level", "t6", domainfolder.Placement{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo := Seeded(t, Roots{})

			err := repo.Agent.Placement.Place(ctx, Space, tc.thread, tc.placement)

			require.NoError(t, err)
			got, found, err := repo.Placement(ctx, Space, tc.thread)
			require.NoError(t, err)
			assert.True(t, found)
			assert.Equal(t, tc.placement.Folder, got.Folder)
			assert.Equal(t, tc.placement.ParentThread, got.ParentThread)
		})
	}
}

func TestAgentPlacement_Standing(t *testing.T) {
	ctx := context.Background()
	placer := Seeded(t, Roots{}).Agent.Placement
	for _, order := range []int{0, 1} {
		at := domainfolder.Placement{Folder: Loose, Order: order}
		require.NoError(t, placer.Put(ctx, Space, "t1", domainfolder.Drop{}))
		require.NoError(t, placer.Put(ctx, Space, "other", domainfolder.Drop{At: domainfolder.Placement{Folder: Loose}}))
		require.NoError(t, placer.Put(ctx, Space, "t1", domainfolder.Drop{At: at}))

		got, err := placer.Standing(ctx, "t1")

		require.NoError(t, err)
		assert.Equal(t, &at, got)
	}
	none, err := placer.Standing(ctx, "ghost")
	require.NoError(t, err)
	assert.Nil(t, none)
}

func TestAgentPlacement_Path(t *testing.T) {
	tests := []struct {
		name    string
		folder  string
		want    string
		wantErr error
	}{
		{"an owned folder's own path", "repo", RepoPath, nil},
		{"a user folder inside it takes the nearest path above", InsideRepo, RepoPath, nil},
		{"a folder with no path above", Loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Placement.Path(context.Background(), tc.folder)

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
		{"a user folder", Loose, domainfolder.Ready(), nil},
		{"an unknown folder", "ghost", domainfolder.State{}, folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Placement.State(context.Background(), tc.folder)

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
		{"an Extension's folder", "repo", Extension, nil},
		{"a user folder", Loose, "", nil},
		{"an unknown folder", "ghost", "", folder.ErrUnknownFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Seeded(t, Roots{}).Agent.Placement.Owner(context.Background(), tc.folder)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestIdle_NoThreadHoldsAMoveBack(t *testing.T) {
	ctx := context.Background()
	repo := Seeded(t, Roots{})

	err := repo.Agent.Placement.Place(ctx, Space, "t1", domainfolder.Placement{Folder: Loose})

	require.NoError(t, err)
	parent, found, err := repo.Placement(ctx, Space, "t1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, Loose, parent.Folder)
	child, found, err := repo.Placement(ctx, Space, "t2")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "t1", child.ParentThread.String())
}
