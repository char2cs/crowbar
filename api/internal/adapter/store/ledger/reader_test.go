package ledger_test

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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

func TestEarlier_ReadsTurnsNewestFirstWithoutTheirBulkyCalls(t *testing.T) {
	s := newStore(t)
	bulky := mustRow(t, ledgerrow.KindToolCall, "T-r1", ledgertool.Call{ToolID: "a", Phase: ledgertool.Post, Output: strings.Repeat("x", 70_000)})
	_, _, err := s.Append(t.Context(), "c1",
		prompt(t, "r1", "a"), started(t, "r1"), bulky, prompt(t, "r2", "b"), started(t, "r2"), prompt(t, "r3", "c"))
	require.NoError(t, err)
	cases := []struct {
		name  string
		turns []string
		upto  int64
		limit int
		want  []int64
	}{
		{"every named turn", []string{"T-r1", "T-r2"}, 6, 10, []int64{5, 4, 2, 1}},
		{"no further than asked", []string{"T-r1", "T-r2"}, 4, 2, []int64{4, 2}},
		{"no turn", nil, 6, 10, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := s.Earlier(t.Context(), "c1", tc.turns, tc.upto, tc.limit)

			require.NoError(t, err)
			assert.Equal(t, tc.want, seqs(rows))
		})
	}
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

func histories(t *testing.T) map[string][]ledgerrow.Row {
	t.Helper()
	failedMove := []ledgerrow.Row{
		mustRow(t, ledgerrow.KindMove, "", move.Move{Phase: move.Requested, RequestID: "m1", To: "f1"}),
		mustRow(t, ledgerrow.KindMove, "", move.Move{Phase: move.Failed, RequestID: "m1", Reason: "no room"}),
	}
	return map[string][]ledgerrow.Row{
		"no history":          nil,
		"idle":                slices.Concat(exchange(t, "r1", "first"), exchange(t, "r2", "second")),
		"moved before a turn": slices.Concat(exchange(t, "r1", "first"), failedMove, exchange(t, "r2", "second")),
		"never ran":           {prompt(t, "r1", "a"), settle(t, "r1")},
		"waiting prompt":      slices.Concat(exchange(t, "r1", "first"), []ledgerrow.Row{prompt(t, "r2", "b")}),
		"running":             slices.Concat(exchange(t, "r1", "first"), []ledgerrow.Row{prompt(t, "r2", "b"), started(t, "r2")}),
	}
}

func TestSummary_IsWhatTheWholeHistorySays(t *testing.T) {
	for name, rows := range histories(t) {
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

func TestSummaries_SayOfEachChatWhatItsWholeHistorySays(t *testing.T) {
	s := newStore(t)
	chats := histories(t)
	for id, rows := range chats {
		require.NoError(t, s.Import(t.Context(), id, numbered(id, fixedNow(), rows...)))
	}

	got, err := s.Summaries(t.Context(), slices.Collect(maps.Keys(chats)))

	require.NoError(t, err)
	assert.False(t, s.HoldsState("idle"), "listing idle chats never folds their history")
	assert.True(t, s.HoldsState("running"), "a chat at work is read whole")
	want := map[string]ledger.Summary{}
	for id := range chats {
		whole, err := s.State(t.Context(), id)
		require.NoError(t, err)
		want[id] = whole.Summary()
	}
	assert.Equal(t, want, got)
}

func TestSummaries_AChatWithoutAHeadIsReadWhole(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName))
	s, err := ledgerstore.Open(t.Context(), db, clock)
	require.NoError(t, err)
	rows := slices.Concat(exchange(t, "r1", "first"), exchange(t, "r2", "second"))
	require.NoError(t, s.Import(t.Context(), "c1", numbered("c1", fixedNow(), rows...)))
	require.NoError(t, db.Exec(`DELETE FROM chat_ledger_heads`).Error)

	got, err := s.Summaries(t.Context(), []string{"c1"})

	require.NoError(t, err)
	assert.Equal(t, "second", got["c1"].Reply)
	assert.True(t, s.HoldsState("c1"))
}
