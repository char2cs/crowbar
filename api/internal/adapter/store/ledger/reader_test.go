package ledger_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRead_PagesAfterASeq(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1",
		prompt(t, "r1", "a"), started(t, "r1"), prompt(t, "r2", "b"), settle(t, "r2"), prompt(t, "r3", "c"))
	require.NoError(t, err)

	page, err := s.Read(ctx, "c1", 1, 2)
	require.NoError(t, err)
	assert.Equal(t, []int64{2, 3}, seqs(page))

	rest, err := s.Read(ctx, "c1", 3, 0)
	require.NoError(t, err)
	assert.Equal(t, []int64{4, 5}, seqs(rest))

	none, err := s.Read(ctx, "c1", 5, 10)
	require.NoError(t, err)
	assert.Empty(t, none)

	unknown, err := s.Read(ctx, "nobody", 0, 0)
	require.NoError(t, err)
	assert.Empty(t, unknown)
}

func TestRead_ABlobRefIsInUseWhileAToolCallCarriesIt(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	call := func(
		chatID,
		input,
		result string,
	) {
		r, err := ledgerrow.NewRow(ledgerrow.KindToolCall, "T1", "", ledgertool.Call{
			ToolID: "tool-1", Phase: ledgertool.Post, InputRef: input, ResultRef: result,
		})
		require.NoError(t, err)
		_, _, err = s.Append(ctx, chatID, r)
		require.NoError(t, err)
	}
	call("c1", "sha256:in", "sha256:out")
	call("c2", "sha256:in", "")

	refs, err := s.BlobRefs(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, []string{"sha256:in", "sha256:out"}, refs)

	require.NoError(t, s.Forget(ctx, "c1"))
	inUse, err := s.RefsInUse(ctx, refs)
	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"sha256:in": true}, inUse, "another chat still carries only the input")
}

func TestRead_RefsInUseChecksABatchInOnePass(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	call := func(
		chatID,
		input,
		result string,
	) {
		r, err := ledgerrow.NewRow(ledgerrow.KindToolCall, "T1", "", ledgertool.Call{
			ToolID: "tool-1", Phase: ledgertool.Post, InputRef: input, ResultRef: result,
		})
		require.NoError(t, err)
		_, _, err = s.Append(ctx, chatID, r)
		require.NoError(t, err)
	}
	call("c1", "sha256:in", "sha256:out")
	call("c2", "sha256:in", "")

	require.NoError(t, s.Forget(ctx, "c1"))
	inUse, err := s.RefsInUse(ctx, []string{"sha256:in", "sha256:out", "sha256:missing"})
	require.NoError(t, err)
	assert.True(t, inUse["sha256:in"], "another chat still carries it")
	assert.False(t, inUse["sha256:out"])
	assert.False(t, inUse["sha256:missing"])

	empty, err := s.RefsInUse(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, empty)
}

func TestRead_ARowThatCannotBeReadStillHoldsTheFileItNames(
	t *testing.T,
) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	row := mustRow(t, ledgerrow.KindToolCall, "T1", ledgertool.Call{ToolID: "tool-1", Phase: ledgertool.Post, ResultRef: "sha256:torn"})
	_, _, err = s.Append(t.Context(), "c1", row)
	require.NoError(t, err)
	require.NoError(t, db.Exec("UPDATE chat_ledger SET body = ?", `{"resultRef":"sha256:torn"`).Error)

	inUse, err := s.RefsInUse(t.Context(), []string{"sha256:torn", "sha256:other"})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"sha256:torn": true}, inUse)
}

func TestRead_OpenChatsListsOnlyChatsWithOpenWork(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", prompt(t, "r1", "a"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r2", "b"), settle(t, "r2"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c3", prompt(t, "r3", "c"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c3", started(t, "r3"))
	require.NoError(t, err)

	open, err := s.OpenChats(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"c1", "c3"}, open, "a pending prompt and a running turn are open; a settled prompt is not")
}

func TestRead_ARunnersStartNamesItsChatUntilTheChatIsForgotten(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	for chatID, runnerID := range map[string]string{"c1": "r1", "c2": "r12"} {
		r, err := ledgerrow.NewRow(ledgerrow.KindRunnerStarted, "", "", ledgerrunner.Started{RunnerID: runnerID, Provider: "p1"})
		require.NoError(t, err)
		_, _, err = s.Append(ctx, chatID, r)
		require.NoError(t, err)
	}

	chatID, started, ok, err := s.RunnerStart(ctx, "r1")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "c1", chatID)
	assert.Equal(t, "p1", started.Provider)

	require.NoError(t, s.Forget(ctx, "c1"))
	_, _, ok, err = s.RunnerStart(ctx, "r1")
	require.NoError(t, err)
	assert.False(t, ok, "a purged chat's runner is unknown")
}

func TestRead_BlobRefsSkipsRowsThatAreNotToolCallsAndToolCallsItCannotDecode(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	ctx := context.Background()
	call, err := ledgerrow.NewRow(ledgerrow.KindToolCall, "T1", "", ledgertool.Call{
		ToolID: "tool-1", Phase: ledgertool.Post, InputRef: "sha256:in",
	})
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c1", prompt(t, "r1", "a"), call)
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		`INSERT INTO chat_ledger (chat_id, seq, kind, turn_id, scope, at, body) VALUES (?, 3, ?, '', '', 0, ?)`,
		"c1", string(ledgerrow.KindToolCall), []byte("not json"),
	).Error)

	refs, err := s.BlobRefs(ctx, "c1")
	require.NoError(t, err)
	assert.Equal(t, []string{"sha256:in"}, refs)
}

func TestRead_AStoredRowItCannotScanIsUnreadableForItsChatOnly(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	ctx := context.Background()
	_, _, err = s.Append(ctx, "c1", prompt(t, "r1", "a"))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "c2", prompt(t, "r2", "b"))
	require.NoError(t, err)
	require.NoError(t, db.Exec(`UPDATE chat_ledger SET at = 'not-a-time' WHERE chat_id = 'c1'`).Error)

	_, err = s.Read(ctx, "c1", 0, 0)
	require.ErrorIs(t, err, ledgerrow.ErrUnreadable)
	assert.Equal(t, problem.Unavailable, problem.CodeOf(err))
	rows, err := s.Read(ctx, "c2", 0, 0)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, seqs(rows))
}

func compactionRow(
	t *testing.T,
	kind string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindMarker, "", ledgermarker.Marker{Kind: kind})
}

func TestStore_AnOpenCompactionIsEndedAheadOfTheRowThatOutlivesIt(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "c1", compactionRow(t, ledgermarker.CompactionStarted))
	require.NoError(t, err)

	rows, st, err := s.Append(ctx, "c1", prompt(t, "r1", "a"), started(t, "r1"))
	require.NoError(t, err)

	require.Len(t, rows, 3)
	assert.Equal(t, []int64{2, 3, 4}, seqs(rows))
	assert.Equal(t, ledgerrow.KindMarker, rows[1].Kind)
	assert.Equal(t, ledgerrow.KindTurnStarted, rows[2].Kind)
	open, _ := st.Compaction()
	assert.False(t, open)
}

func TestStore_CompactingChatsListsOnlyAnUnendedCompaction(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	_, _, err := s.Append(ctx, "stuck", compactionRow(t, ledgermarker.CompactionStarted))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "done",
		compactionRow(t, ledgermarker.CompactionStarted), compactionRow(t, ledgermarker.CompactionEnded))
	require.NoError(t, err)
	_, _, err = s.Append(ctx, "never", prompt(t, "r1", `"kind":"compaction_started"`))
	require.NoError(t, err)

	chats, err := s.CompactingChats(ctx)

	require.NoError(t, err)
	assert.Equal(t, []string{"stuck"}, chats)
}

func exchange(
	t *testing.T,
	requestID,
	reply string,
) []ledgerrow.Row {
	t.Helper()
	turnID := "T-" + requestID
	return []ledgerrow.Row{
		prompt(t, requestID, "ask"), started(t, requestID),
		mustRow(t, ledgerrow.KindAssistantText, turnID, ledgermessage.AssistantText{
			MessageID: ledgermessage.ReplyID(turnID), Index: ledgermessage.IndexComplete, Text: reply,
		}),
		mustRow(t, ledgerrow.KindTurnEnded, turnID, ledgerturn.Ended{Status: string(ledgerturn.StatusDone)}),
	}
}

func TestSummary_IsWhatTheWholeHistorySays(t *testing.T) {
	failedMove := []ledgerrow.Row{
		mustRow(t, ledgerrow.KindMove, "", move.Move{Phase: move.Requested, RequestID: "m1", To: "f1"}),
		mustRow(t, ledgerrow.KindMove, "", move.Move{Phase: move.Failed, RequestID: "m1", Reason: "no room"}),
	}
	chats := map[string][]ledgerrow.Row{
		"no history":          nil,
		"idle":                slices.Concat(exchange(t, "r1", "first"), exchange(t, "r2", "second")),
		"moved before a turn": slices.Concat(exchange(t, "r1", "first"), failedMove, exchange(t, "r2", "second")),
		"never ran":           {prompt(t, "r1", "a"), settle(t, "r1")},
		"waiting prompt":      slices.Concat(exchange(t, "r1", "first"), []ledgerrow.Row{prompt(t, "r2", "b")}),
		"running":             slices.Concat(exchange(t, "r1", "first"), []ledgerrow.Row{prompt(t, "r2", "b"), started(t, "r2")}),
	}
	for name, rows := range chats {
		t.Run(name, func(t *testing.T) {
			s := newStore(t)
			require.NoError(t, s.Import(t.Context(), "c1", numbered("c1", fixedNow(), rows...)))

			got, err := s.Summary(t.Context(), "c1")

			require.NoError(t, err)
			whole, err := s.State(t.Context(), "c1")
			require.NoError(t, err)
			assert.Equal(t, whole.Summary(), got)
		})
	}
}

func TestSummary_AnIdleChatIsSummedUpWithoutItsHistory(t *testing.T) {
	s := newStore(t)
	rows := slices.Concat(exchange(t, "r1", "first"), exchange(t, "r2", "second"))
	require.NoError(t, s.Import(t.Context(), "c1", numbered("c1", fixedNow(), rows...)))

	got, err := s.Summary(t.Context(), "c1")

	require.NoError(t, err)
	assert.Equal(t, "second", got.Reply)
	assert.False(t, s.HoldsState("c1"), "listing an idle chat never folds its history")
}
