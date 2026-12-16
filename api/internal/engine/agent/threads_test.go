package agent_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/lsp"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var (
	_ folder.Working        = (*agent.Threads)(nil)
	_ structure.ReadThreads = (*agent.Threads)(nil)
	_ lsp.Threads           = (*agent.Threads)(nil)

	_ structure.DeleteThreads   = (*agent.Threads)(nil)
	_ structure.SpaceThreads    = (*agent.Threads)(nil)
	_ reconcile.BootOpDeletions = (*agent.Threads)(nil)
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

func (w world) afterATurn(
	t *testing.T,
	id string,
) {
	t.Helper()
	started, err := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{RequestID: requestID})
	require.NoError(t, err)
	ended, err := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{Status: string(ledger.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, started, ended)
	require.NoError(t, err)
}

func (w world) markers(
	t *testing.T,
	id string,
) (
	got []ledger.Marker,
) {
	t.Helper()
	rows, err := w.ledger.Read(t.Context(), id, 0, 100)
	require.NoError(t, err)
	for _, row := range rows {
		if row.Kind != ledger.KindMarker {
			continue
		}
		body, err := ledger.DecodeBody[ledger.Marker](row)
		require.NoError(t, err)
		got = append(got, body)
	}
	return got
}

func TestThreadsSetSelection_RecordsAMarkerForEachHalfThatChangedAfterATurn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.afterATurn(t, "t1")

	require.NoError(t, w.agent.Threads().SetSelection(t.Context(), "t1", "opus", "high"))
	require.NoError(t, w.agent.Threads().SetSelection(t.Context(), "t1", "opus", "low"))
	require.NoError(t, w.agent.Threads().SetSelection(t.Context(), "t1", "opus", "low"))

	assert.Equal(t, []ledger.Marker{
		{Kind: ledger.MarkerModelChanged, Detail: "opus"},
		{Kind: ledger.MarkerEffortChanged, Detail: "high"},
		{Kind: ledger.MarkerEffortChanged, Detail: "low"},
	}, w.markers(t, "t1"))
}

func TestThreadsSetSelection_RecordsNoMarkerBeforeTheFirstTurn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Threads().SetSelection(t.Context(), "t1", "opus", "high"))

	assert.Empty(t, w.markers(t, "t1"))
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

	ids, err := w.agent.Threads().Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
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

func TestThreadsCreate_RefusesAProviderTheUserDisabled(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.preferences.Save(t.Context(), domain.AgentProviderPreference{ProviderID: claude, Disabled: true}))

	_, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
		ID: "t1", SpaceID: spaceID, Folder: folderKey, ProviderID: claude, Surface: agent.SurfaceChat,
	})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
	_, getErr := w.agent.Threads().Get(t.Context(), "t1")
	require.Error(t, getErr)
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

func TestThreadsSetPermissionLevel_TheLatestChoiceWins(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, w.agent.Threads().SetPermissionLevel(t.Context(), "t1", "guarded"))
	require.NoError(t, w.agent.Threads().SetPermissionLevel(t.Context(), "t1", "trusted"))

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "trusted", got.PermissionLevel)
	assert.True(t, got.PermissionLevelExplicit)
}

func TestThreadsSetSurface_SwitchesBetweenChatAndTerminal(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Threads().SetSurface(t.Context(), "t1", "terminal")
	require.NoError(t, err)

	got, err := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "terminal", got.Surface)
	_, bogusErr := w.agent.Threads().SetSurface(t.Context(), "t1", "bogus")
	require.Error(t, bogusErr)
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
	Delete(ctx context.Context, id string) ([]string, error)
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

func TestThreadsSetSurface_GoesToTerminalAndBackToChat(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)
	require.NoError(t, err)
	mid, midErr := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, midErr)
	_, chatErr := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceChat)
	require.NoError(t, chatErr)
	end, endErr := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, endErr)

	assert.Equal(t, agent.SurfaceTerminal, mid.Surface)
	assert.Equal(t, agent.SurfaceChat, end.Surface)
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

func TestThreadsSetSurface_AnswersTheLiveTerminalSession(t *testing.T) {
	tests := []struct {
		name     string
		surface  string
		attached string
		want     string
	}{
		{name: "runner terminal", surface: agent.SurfaceTerminal, want: "term-runner"},
		{name: "attached view wins", surface: agent.SurfaceTerminal, attached: "term-attached", want: "term-attached"},
		{name: "chat has none", surface: agent.SurfaceChat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.create(t, "t1")
			live := agent.StagesOf(w.agent).Live
			require.NoError(t, live.Table.Add(model.Runner{
				ID: "r1", ProviderID: claude, CurrentChatID: "t1", TerminalSession: "term-runner",
			}))
			if tc.attached != "" {
				live.Attached.Set("r1", thread.LiveAttachedView[*spawn.AliasDescriptor]{TerminalSessionID: tc.attached})
			}

			got, err := w.agent.Threads().SetSurface(t.Context(), "t1", tc.surface)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestThreadsSetSurface_WithoutALiveRunnerAnswersNoSession(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	got, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestThreadsIsWorking_IsFalseForAThreadNoTurnRuns(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	assert.False(t, w.agent.Threads().IsWorking("t1"))
	assert.False(t, w.agent.Threads().IsWorking("unknown"))
}

func TestThreadsCwd_IsTheDirectoryTheThreadWorksIn(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	cwd, err := w.agent.Threads().Cwd(t.Context(), "t1")
	_, missing := w.agent.Threads().Cwd(t.Context(), "nope")

	require.NoError(t, err)
	assert.Equal(t, folderDir, cwd)
	require.Error(t, missing)
}

func TestThreadsSnapshot_ListsTheThreadsOfOneSpaceWithTheOffsetOfTheirStream(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")

	threads, offset, err := w.agent.Threads().Snapshot(t.Context(), spaceID)
	other, _, otherErr := w.agent.Threads().Snapshot(t.Context(), "other")

	require.NoError(t, err)
	require.NoError(t, otherErr)
	assert.Len(t, threads, 2)
	assert.Equal(t, int64(offsetSeq), offset)
	assert.Empty(t, other)
}

func TestThreadsState_ReadsThePhaseOfAThreadAndRefusesOneThatIsGone(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	state, err := w.agent.Threads().State(t.Context(), "t1")
	_, missing := w.agent.Threads().State(t.Context(), "nope")

	require.NoError(t, err)
	require.Error(t, missing)
	assert.Equal(t, "pending", state)
}

func TestThreadsDeleted_TellsAThreadThatWasDeletedFromOneThatNeverExisted(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	live, liveErr := w.agent.Threads().Deleted(t.Context(), "t1")
	require.NoError(t, liveErr)
	_, deleteErr := w.agent.Threads().Delete(t.Context(), "t1")
	require.NoError(t, deleteErr)

	gone, goneErr := w.agent.Threads().Deleted(t.Context(), "t1")
	never, neverErr := w.agent.Threads().Deleted(t.Context(), "nope")

	require.NoError(t, goneErr)
	require.NoError(t, neverErr)
	assert.False(t, live)
	assert.True(t, gone)
	assert.False(t, never)
}

func TestThreadsStop_StopsTheRunOfAThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Runs().Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)
	require.NoError(t, err)

	require.NoError(t, w.agent.Threads().Stop(t.Context(), "t1"))

	assert.False(t, w.agent.Threads().IsWorking("t1"))
}

const codex = "codex"

func (w world) liveAPIRunner(
	t *testing.T,
	threadID string,
	turned bool,
) *thread.LiveConn[*protocol.APIConn, *spawn.AliasDescriptor] {
	t.Helper()
	_, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
		ID: threadID, SpaceID: spaceID, Folder: folderKey, ProviderID: codex, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	bound, err := ledger.NewRow(ledger.KindSessionBound, "", "", ledger.SessionBound{
		Provider: codex, SessionID: "S1", Cause: ledger.CauseAssigned,
	})
	require.NoError(t, err)
	rows := []ledger.Row{bound}
	if turned {
		started, startErr := ledger.NewRow(ledger.KindTurnStarted, "T-1", "", ledger.TurnStarted{Provider: codex, SessionID: "S1"})
		require.NoError(t, startErr)
		ended, endErr := ledger.NewRow(ledger.KindTurnEnded, "T-1", "", ledger.TurnEnded{Status: string(ledger.TurnStatusDone)})
		require.NoError(t, endErr)
		rows = append(rows, started, ended)
	}
	_, _, err = w.ledger.Append(t.Context(), threadID, rows...)
	require.NoError(t, err)
	stages := agent.StagesOf(w.agent)
	d, err := stages.Descriptors.Get(t.Context(), codex, nil)
	require.NoError(t, err)
	in, out, peer := testutil.StdioPipe(t)
	go serveHandshake(peer)
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	conn := thread.NewLiveConn[*protocol.APIConn, *spawn.AliasDescriptor](driver, func() {}, func() {})
	conn.Bind(d, model.TemplateCtx{Cwd: folderDir, ChatID: threadID, Tmp: t.TempDir()})
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: codex, CurrentChatID: threadID}))
	stages.Live.Table.MarkStarted("r1")
	stages.Live.Conns.Set("r1", conn)
	return conn
}

func serveHandshake(
	peer *testutil.LinePeer,
) {
	var hello struct {
		ID any `json:"id"`
	}
	if peer.ReadJSON(&hello) != nil {
		return
	}
	if peer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	_, _ = peer.Read()
	_, _ = peer.Read()
}

func TestThreadsSetSurface_HandsTheAPIProcessOverToTheNativeView(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1", true)
	live := agent.StagesOf(w.agent).Live

	got, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Equal(t, "session-1", got)
	require.Len(t, w.terminal.created, 1)
	assert.Equal(t, os.Args[0], w.terminal.created[0][0])
	assert.Equal(t, []string{"resume", "S1"}, w.terminal.created[0][2:4])
	assert.True(t, conn.Detached())
	_, connected := live.Conns.Get("r1")
	assert.False(t, connected)
	view, showing := live.Attached.Get("r1")
	assert.True(t, showing)
	assert.Equal(t, "S1", view.Template.Session)
	assert.Equal(t, agent.SurfaceTerminal, live.Surfaces.Get("r1"))
	_, running := live.Table.ByRunner("r1")
	assert.True(t, running)
}

func TestThreadsSetSurface_KeepsTheAPIProcessWhenTheConversationHasNotTurned(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1", false)

	got, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, w.terminal.created)
	assert.False(t, conn.Detached())
}

func TestThreadsSetSurface_RefusesTheNativeViewWhileATurnRuns(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1", true)
	agent.StagesOf(w.agent).Live.Running.Begin("t1")

	_, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.ErrorIs(t, err, thread.ErrBusy)
	assert.False(t, conn.Detached())
}
