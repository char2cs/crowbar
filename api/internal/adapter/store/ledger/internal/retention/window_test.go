package retention_test

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func ended(
	t *testing.T,
	requestID string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindTurnEnded, "T-"+requestID, ledgerturn.Ended{Status: "done"})
}

func turns(
	t *testing.T,
	s *ledgerstore.Store,
	n int,
) {
	t.Helper()
	for i := 1; i <= n; i++ {
		id := "r" + string(rune('0'+i))
		_, _, err := s.Append(context.Background(), "c1", prompt(t, id, id), started(t, id), ended(t, id))
		require.NoError(t, err)
	}
}

func TestWindow_TakesTheNewestRowsInWholeTurns(t *testing.T) {
	s := newStore(t)
	turns(t, s, 4)

	after, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Rows: 4})
	require.NoError(t, err)
	assert.Equal(t, int64(6), after, "turn 3, which the newest 4 rows cut, comes whole")

	all, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Rows: 12})
	require.NoError(t, err)
	assert.Zero(t, all, "a window wider than the chat is all of it")
}

func TestWindow_PullsInATurnNamedInsideIt(t *testing.T) {
	s := newStore(t)
	turns(t, s, 4)
	late := mustRow(t, ledgerrow.KindAssistantText, "T-r2", message.AssistantText{MessageID: "m", Index: -1, Text: "late"})
	late.Scope = "sub-1"
	_, _, err := s.Append(t.Context(), "c1", prompt(t, "r5", "r5"), started(t, "r5"), late)
	require.NoError(t, err)

	pulled, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Rows: 1})

	require.NoError(t, err)
	assert.Equal(t, int64(3), pulled)
}

func TestRegression_WindowStaysWithinItsBytesInsideOneLongTurn(t *testing.T) {
	const page = 20_000
	cases := []struct {
		name  string
		calls int
	}{
		{"a turn of 200 calls", 200},
		{"a turn of 2,000 calls", 2000},
		{"a turn of 10,000 calls", 10000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newStore(t)
			rows := append([]ledgerrow.Row{prompt(t, "r1", "go"), started(t, "r1")}, calls(t, tc.calls)...)
			_, _, err := s.Append(t.Context(), "c1", rows...)
			require.NoError(t, err)

			byBytes, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: page})
			require.NoError(t, err)
			byRows, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Rows: 12, Bytes: page})
			require.NoError(t, err)

			assert.Equal(t, int64(12), int64(len(rows))-byRows)
			assert.InDelta(t, 36, int64(len(rows))-byBytes, 4)
		})
	}
}

func calls(
	t *testing.T,
	n int,
) (
	rows []ledgerrow.Row,
) {
	t.Helper()
	title := strings.Repeat("x", 300)
	for i := range n {
		call := ledgertool.Call{ToolID: strconv.Itoa(i), Phase: ledgertool.Pre, Title: title}
		rows = append(rows, mustRow(t, ledgerrow.KindToolCall, "T-r1", call))
	}
	return rows
}

func bulky(
	t *testing.T,
	s *ledgerstore.Store,
	n,
	size int,
) {
	t.Helper()
	text := strings.Repeat("x", size)
	for i := 1; i <= n; i++ {
		id := "r" + string(rune('0'+i))
		_, _, err := s.Append(context.Background(), "c1", prompt(t, id, text), started(t, id), ended(t, id))
		require.NoError(t, err)
	}
}

func TestWindow_ABytesBudgetTakesTheNewestWholeTurnsThatFit(t *testing.T) {
	s := newStore(t)
	bulky(t, s, 5, 1000)

	after, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: 2500})
	require.NoError(t, err)
	assert.Equal(t, int64(9), after, "turn 4, which the budget cuts, comes whole")

	tiny, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: 1})
	require.NoError(t, err)
	assert.Equal(t, int64(14), tiny, "the newest row is always sent, however small the budget")

	all, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: 1 << 20})
	require.NoError(t, err)
	assert.Zero(t, all, "a budget past the chat is all of it")
}

func TestWindow_RowsAndBytesBoundTogether(t *testing.T) {
	s := newStore(t)
	bulky(t, s, 5, 10)

	after, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Rows: 4, Bytes: 1 << 20})
	require.NoError(t, err)
	assert.Equal(t, int64(9), after, "the rows bound is the tighter one")
}

func TestWindow_UptoPagesTheTurnsBehindARowWithoutCrossingIt(t *testing.T) {
	s := newStore(t)
	bulky(t, s, 5, 1000)

	after, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Upto: 9, Bytes: 1500})
	require.NoError(t, err)
	assert.Equal(t, int64(6), after, "turn 3 ends at seq 9 and, cut by the budget, comes whole")

	first, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Upto: 3, Bytes: 1 << 20})
	require.NoError(t, err)
	assert.Zero(t, first, "nothing is older than the first turn")
}

func TestWindow_APreviewCapCountsABulkyRowAtItsPreviewSize(t *testing.T) {
	s := newStore(t)
	text := strings.Repeat("x", 50000)
	for i := 1; i <= 4; i++ {
		id := "r" + string(rune('0'+i))
		_, _, err := s.Append(t.Context(), "c1", prompt(t, id, id), started(t, id),
			mustRow(t, ledgerrow.KindReasoning, "T-"+id, message.Reasoning{Text: text}), ended(t, id))
		require.NoError(t, err)
	}

	whole, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: 6000})
	require.NoError(t, err)
	assert.Equal(t, int64(15), whole, "a 50 KB row overflows the budget: what comes after it")

	cut, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: 6000, Preview: ledgerrow.PreviewCaps{Detail: 2000}})
	require.NoError(t, err)
	assert.Equal(t, int64(8), cut, "cut to 2 KB the reasoning fits twice over: two turns")
}

func TestRegression_WindowCountsABulkyToolOutputAtItsPreviewSize(t *testing.T) {
	s := newStore(t)
	out := strings.Repeat("x", 50000)
	for i := 1; i <= 4; i++ {
		id := "r" + string(rune('0'+i))
		_, _, err := s.Append(t.Context(), "c1", prompt(t, id, id), started(t, id),
			mustRow(t, ledgerrow.KindToolCall, "T-"+id, ledgertool.Call{ToolID: id, Phase: ledgertool.Post, Output: out}), ended(t, id))
		require.NoError(t, err)
	}

	cut, err := s.Window(t.Context(), "c1", ledgerrow.WindowSpec{Bytes: 6000, Preview: ledgerrow.PreviewCaps{Detail: 2000}})
	require.NoError(t, err)
	assert.Equal(t, int64(8), cut, "a 50 KB output previewed to 2 KB fits twice over: two turns, not one")
}

func newStore(t *testing.T) *ledgerstore.Store {
	t.Helper()
	s, err := ledgerstore.Open(t.Context(), openDB(t, filepath.Join(t.TempDir(), ledgerstore.FileName)), clock)
	require.NoError(t, err)
	return s
}

func mustRow[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID string,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return r
}

func prompt(
	t *testing.T,
	requestID,
	text string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindUserMessage, "T-"+requestID, ledgerprompt.UserMessage{
		RequestID: requestID, Text: text, Origin: ledgerprompt.OriginCrowbar, Delivery: ledgerprompt.DeliveryRestart,
	})
}

func started(
	t *testing.T,
	requestID string,
) ledgerrow.Row {
	t.Helper()
	return mustRow(t, ledgerrow.KindTurnStarted, "T-"+requestID, ledgerturn.Started{RequestID: requestID})
}
