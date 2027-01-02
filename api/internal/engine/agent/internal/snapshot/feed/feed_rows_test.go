package feed_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
)

func bulkyCall(
	t *testing.T,
	seq int64,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindToolCall, "T1", "", session.ToolCall{
		ToolID: "tool", Phase: session.ToolPost, Name: "edit", Diff: strings.Repeat("+line\n", 20000),
	})
	require.NoError(t, err)
	row.ChatID, row.Seq = "t1", seq
	return row
}

func rowSeqs(
	rows []ledger.Row,
) (
	seqs []int64,
) {
	for _, row := range rows {
		seqs = append(seqs, row.Seq)
	}
	return seqs
}

func TestFeedRowsPagesBackFromBefore(t *testing.T) {
	tests := []struct {
		name      string
		bytes     int64
		wantBytes int64
	}{
		{"a small page is kept", 100, 100},
		{"a zero page is raised to one byte", 0, 1},
		{"a huge page is capped", feed.MaxPageBytes * 4, feed.MaxPageBytes},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			subject, led, _ := NewFeed(SeqRows(1, 9))
			led.StubbedWindow = 2

			page, err := subject.Rows(t.Context(), "t1", 5, tc.bytes)

			require.NoError(t, err)
			assert.Equal(t, int64(2), page.From)
			assert.Equal(t, []int64{3, 4, 5}, rowSeqs(page.Rows))
			assert.Equal(t, []frame.WindowSpec{{Bytes: tc.wantBytes, Upto: 5, Preview: pageCaps()}}, led.Specs)
		})
	}
}

func TestFeedRowsEmptyPageIsAnEmptyList(t *testing.T) {
	subject, led, _ := NewFeed(SeqRows(1, 3))
	led.StubbedWindow = 3

	page, err := subject.Rows(t.Context(), "t1", 3, 100)

	require.NoError(t, err)
	assert.NotNil(t, page.Rows)
	assert.Empty(t, page.Rows)
}

func TestFeedRowsPreviewsBulkyBodiesAndRowReturnsThemWhole(t *testing.T) {
	call := bulkyCall(t, 1)
	subject, _, _ := NewFeed([]ledger.Row{call})

	page, err := subject.Rows(t.Context(), "t1", 1, 1<<20)
	require.NoError(t, err)
	require.Len(t, page.Rows, 1)
	whole, err := subject.Row(t.Context(), "t1", 1)
	require.NoError(t, err)

	assert.Equal(t, []string{"diff"}, page.Rows[0].Trimmed)
	assert.Less(t, len(page.Rows[0].Body), 10000)
	assert.Greater(t, len(whole.Body), 100000)
	assert.Empty(t, whole.Trimmed)
}

func TestFeedRowsRejectsBadInput(t *testing.T) {
	tests := []struct {
		name     string
		threadID string
		before   int64
		wantErr  error
	}{
		{"before below one", "t1", 0, problem.ErrInvalidArgument},
		{"unknown thread", "nope", 3, frame.ErrThreadNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			subject, _, _ := NewFeed(SeqRows(1, 3))

			_, err := subject.Rows(t.Context(), tc.threadID, tc.before, 100)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestFeedRowReadsOneRow(t *testing.T) {
	tests := []struct {
		name     string
		threadID string
		seq      int64
		wantSeq  int64
		wantErr  error
	}{
		{"an existing row", "t1", 2, 2, nil},
		{"a seq past the head", "t1", 7, 0, problem.ErrNotFound},
		{"a seq below one", "t1", 0, 0, problem.ErrNotFound},
		{"an unknown thread", "nope", 2, 0, frame.ErrThreadNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			subject, _, _ := NewFeed(SeqRows(1, 3))

			row, err := subject.Row(t.Context(), tc.threadID, tc.seq)

			requireOutcome(t, err, tc.wantErr)
			assert.Equal(t, tc.wantSeq, row.Seq)
		})
	}
}

func stepsBefore(
	page frame.RowsPage,
) int64 {
	if page.Earlier == nil {
		return 0
	}
	return page.Earlier.Steps
}

func TestFeedRowsTellsTheStepsThatStandBeforeThePage(t *testing.T) {
	const steps = 1000
	rows := []ledger.Row{rowAt(t, 1, ledger.KindTurnStarted, session.TurnStarted{})}
	for seq := int64(2); seq <= steps+1; seq++ {
		id := strconv.FormatInt(seq, 10)
		rows = append(rows, rowAt(t, seq, ledger.KindToolCall, session.ToolCall{ToolID: id, Phase: session.ToolPost}))
	}
	tests := []struct {
		name string
		from int64
		want int64
	}{
		{"in the middle of a long turn", 901, 900},
		{"at the beginning of the turn", 1, 0},
		{"with nothing before it", 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			subject, led, _ := NewFeed(rows)
			led.StubbedWindow = tc.from

			page, err := subject.Rows(t.Context(), "t1", steps+1, 5000)

			require.NoError(t, err)
			assert.Equal(t, tc.want, stepsBefore(page))
		})
	}
}
