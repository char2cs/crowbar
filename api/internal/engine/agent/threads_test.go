package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func (w world) requestMove(
	t *testing.T,
	id string,
) {
	t.Helper()
	order := 3
	row, err := ledger.NewRow(ledger.KindMove, "", "", ledger.Move{
		Phase: ledger.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, row)
	require.NoError(t, err)
}

func TestThreadsCreate_StoresAPendingThreadWhereItsFolderIs(t *testing.T) {
	w := newWorld(t)

	record := w.create(t, "t1")

	assert.Equal(t, "pending", record.State)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Equal(t, []placed{{thread: "t1", placement: folder.Placement{Folder: folderKey}}}, w.placement.placed)
}

func TestThreadsSetSelection_StoresTheModelAndEffort(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Threads().SetSelection(t.Context(), "t1", "opus", "high"))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "opus", got.Model)
	assert.Equal(t, "high", got.Effort)
	require.Error(t, w.agent.Threads().SetSelection(t.Context(), "nope", "opus", "high"))
}

func TestThreadsGet_ReturnsTheStoredThread(t *testing.T) {
	w := newWorld(t)
	created := w.create(t, "t1")

	got, err := w.agent.Threads().Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	_, missing := w.agent.Threads().Get(t.Context(), "nope")
	require.Error(t, missing)
}

func TestThreadsList_ReturnsTheThreadsOfOneSpace(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	listed, err := w.agent.Threads().List(t.Context(), spaceID)
	other, otherErr := w.agent.Threads().List(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Len(t, listed, 2)
	assert.Empty(t, other)
}

func TestThreadsRename_SetsTheTitle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Threads().Rename(t.Context(), "t1", "New title", "user"))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "New title", got.Title)
}

func TestThreadsDelete_RemovesTheSubtreeAndRefusesNothingIdle(t *testing.T) {
	w := newWorld(t)
	w.create(t, "root")
	w.create(t, "child")
	w.subtrees["root"] = []string{"root", "child"}

	require.NoError(t, w.agent.Threads().Delete(t.Context(), "root"))

	_, rootErr := w.agent.Threads().Get(t.Context(), "root")
	_, childErr := w.agent.Threads().Get(t.Context(), "child")
	require.Error(t, rootErr)
	require.Error(t, childErr)
}

func TestThreadsApplyMove_PlacesTheThreadAndSetsItsCwd(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t, "t1")

	require.NoError(t, w.agent.Threads().ApplyMove(t.Context(), "t1", requestID, "note"))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, targetDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsFailMove_ClosesTheRequestAndKeepsTheThreadWhereItIs(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestMove(t, "t1")

	require.NoError(t, w.agent.Threads().FailMove(t.Context(), "t1", requestID, "boom"))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, folderDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsFailAndRetry_MoveAThreadThroughFailedAndBackToPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	failed, err := w.agent.Threads().Fail(t.Context(), "t1", "boom")
	require.NoError(t, err)
	retried, retryErr := w.agent.Threads().Retry(t.Context(), "t1")

	require.NoError(t, retryErr)
	assert.Equal(t, "failed", failed.State)
	assert.Equal(t, "boom", failed.Reason)
	assert.Equal(t, "pending", retried.State)
}

func TestThreadsSetPermissionLevel(t *testing.T) {
	tests := []struct {
		name    string
		level   string
		wantErr bool
	}{
		{"a level the provider declares", "guarded", false},
		{"a level it does not", "nope", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "t1")

			err := w.agent.Threads().SetPermissionLevel(t.Context(), "t1", tc.level)

			assert.Equal(t, tc.wantErr, err != nil)
			got, getErr := w.agent.Threads().Get(t.Context(), "t1")
			require.NoError(t, getErr)
			assert.Equal(t, tc.wantErr, got.PermissionLevel != tc.level)
			assert.Equal(t, !tc.wantErr, got.PermissionLevelExplicit)
		})
	}
}

func TestThreadsSetSurface_SwitchesBetweenChatAndTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Threads().SetSurface(t.Context(), "t1", "terminal"))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "terminal", got.Surface)
	require.Error(t, w.agent.Threads().SetSurface(t.Context(), "t1", "bogus"))
}

func TestThreadsStart_MakesAThreadWithoutAQueuedPromptReady(t *testing.T) {
	w := newWorld(t)
	_, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: claude, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)

	started, err := w.agent.Threads().Start(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "ready", started.State)
}

func TestThreadsMove_RequestsAMoveThatCancelMoveWithdraws(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	order := 3
	move := ledger.Move{Phase: ledger.MoveRequested, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir}

	quiet, err := w.agent.Threads().Move(t.Context(), "t1", move)
	require.NoError(t, err)
	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, requested := state.PendingMove()
	require.NoError(t, w.agent.Threads().CancelMove(t.Context(), "t1", "withdrawn"))
	state, err = w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, stillOpen := state.PendingMove()

	assert.True(t, quiet)
	assert.True(t, requested)
	assert.False(t, stillOpen)
}

type creatingStarter interface {
	Create(ctx context.Context, spec agent.ThreadSpec) (agent.Thread, error)
	Start(ctx context.Context, id string) (agent.Thread, error)
	Fail(ctx context.Context, id string, reason string) (agent.Thread, error)
}

type retrier interface {
	Retry(ctx context.Context, id string) (agent.Thread, error)
}

type deleterMover interface {
	Delete(ctx context.Context, id string) error
	Move(ctx context.Context, id string, move ledger.Move) (bool, error)
}

type moveEnder interface {
	ApplyMove(ctx context.Context, id string, requestID string, note string) error
	FailMove(ctx context.Context, id string, requestID string, reason string) error
}

func TestThreads_SatisfyTheConsumerSideInterfacesOfTheFlows(t *testing.T) {
	w := newWorld(t)
	threads := w.agent.Threads()

	var (
		_ creatingStarter = threads
		_ retrier         = threads
		_ deleterMover    = threads
		_ moveEnder       = threads
	)
}

func TestThreadsSetSurface_AcceptsEachKnownSurfaceBothWays(t *testing.T) {
	tests := []struct {
		name    string
		first   string
		second  string
		wantErr bool
	}{
		{"chat to terminal and back", agent.SurfaceTerminal, agent.SurfaceChat, false},
		{"an unknown surface", "bogus", agent.SurfaceChat, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "t1")

			firstErr := w.agent.Threads().SetSurface(t.Context(), "t1", tc.first)
			mid, midErr := w.agent.Threads().Get(t.Context(), "t1")
			require.NoError(t, midErr)
			secondErr := w.agent.Threads().SetSurface(t.Context(), "t1", tc.second)
			end, endErr := w.agent.Threads().Get(t.Context(), "t1")
			require.NoError(t, endErr)

			assert.Equal(t, tc.wantErr, firstErr != nil)
			require.NoError(t, secondErr)
			if !tc.wantErr {
				assert.Equal(t, tc.first, mid.Surface)
			}
			assert.Equal(t, tc.second, end.Surface)
		})
	}
}

func TestThreadsCreate_AnExistingIDIsNotStoredTwice(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	w.create(t, "t1")

	listed, err := w.agent.Threads().List(t.Context(), spaceID)
	require.NoError(t, err)
	assert.Len(t, listed, 1)
}

func TestThreadsRename_RefusesAMissingThread(t *testing.T) {
	w := newWorld(t)

	err := w.agent.Threads().Rename(t.Context(), "nope", "title", "user")

	require.Error(t, err)
}
