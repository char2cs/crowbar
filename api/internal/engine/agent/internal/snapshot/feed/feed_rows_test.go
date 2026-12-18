package feed_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func bulkyCall(
	t *testing.T,
	seq int64,
) transcript.AliasLedgerRow {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindToolCall, "T1", "", ledger.ToolCall{
		ToolID: "tool", Phase: ledger.ToolPost, Name: "edit", Diff: strings.Repeat("+line\n", 20000),
	})
	require.NoError(t, err)
	row.ChatID, row.Seq = "t1", seq
	return row
}

func rowSeqs(
	rows []transcript.AliasLedgerRow,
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
			feed, led, _ := feedfix.NewFeed(feedfix.SeqRows(1, 9))
			led.StubbedWindow = 2

			page, err := feed.Rows(t.Context(), "t1", 5, tc.bytes)

			require.NoError(t, err)
			assert.Equal(t, int64(2), page.From)
			assert.Equal(t, []int64{3, 4, 5}, rowSeqs(page.Rows))
			assert.Equal(t, []frame.WindowSpec{{Bytes: tc.wantBytes, Upto: 5, PreviewCap: 8 << 10}}, led.Specs)
		})
	}
}

func TestFeedRowsEmptyPageIsAnEmptyList(t *testing.T) {
	feed, led, _ := feedfix.NewFeed(feedfix.SeqRows(1, 3))
	led.StubbedWindow = 3

	page, err := feed.Rows(t.Context(), "t1", 3, 100)

	require.NoError(t, err)
	assert.NotNil(t, page.Rows)
	assert.Empty(t, page.Rows)
}

func TestFeedRowsPreviewsBulkyBodiesAndRowReturnsThemWhole(t *testing.T) {
	call := bulkyCall(t, 1)
	feed, _, _ := feedfix.NewFeed([]transcript.AliasLedgerRow{call})

	page, err := feed.Rows(t.Context(), "t1", 1, 1<<20)
	require.NoError(t, err)
	require.Len(t, page.Rows, 1)
	whole, err := feed.Row(t.Context(), "t1", 1)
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
		{"before below one", "t1", 0, transcript.ErrProblemInvalidArgument},
		{"unknown thread", "nope", 3, frame.ErrThreadNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed, _, _ := feedfix.NewFeed(feedfix.SeqRows(1, 3))

			_, err := feed.Rows(t.Context(), tc.threadID, tc.before, 100)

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
		{"a seq past the head", "t1", 7, 0, transcript.ErrProblemNotFound},
		{"a seq below one", "t1", 0, 0, transcript.ErrProblemNotFound},
		{"an unknown thread", "nope", 2, 0, frame.ErrThreadNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed, _, _ := feedfix.NewFeed(feedfix.SeqRows(1, 3))

			row, err := feed.Row(t.Context(), tc.threadID, tc.seq)

			requireOutcome(t, err, tc.wantErr)
			assert.Equal(t, tc.wantSeq, row.Seq)
		})
	}
}
