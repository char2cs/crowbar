package draft_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func wholeOf(
	drafts Drafts,
	rowDelta delta.RowDraftDelta,
) string {
	for _, text := range drafts.Unrecorded(TestChat, TestRunner, rowDelta.TurnID, rowDelta.Kind) {
		if text.ID == rowDelta.ID && text.Scope == rowDelta.Scope {
			return text.Text
		}
	}
	return ""
}

func observed(
	drafts Drafts,
	rowDelta delta.RowDraftDelta,
) string {
	drafts.Observe(TestChat, TestRunner, rowDelta)
	return wholeOf(drafts, rowDelta)
}

func framed(
	drafts Drafts,
	runnerID string,
	rowDelta delta.RowDraftDelta,
) *session.FeedDelta {
	return drafts.Observe(TestChat, runnerID, rowDelta)
}

func mustRow(
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	body any,
) ledger.Row {
	t.Helper()
	made, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return made
}

func TestRowDraftsAnswerStreams(t *testing.T) {
	cases := []struct {
		name  string
		steps []delta.RowDraftDelta
		want  string
	}{
		{
			name: "an unnumbered increment takes the next place",
			steps: []delta.RowDraftDelta{
				{TurnID: "T1", ID: "m1", Text: "the "},
				{TurnID: "T1", ID: "m1", Text: "answer"},
			},
			want: "the answer",
		},
		{
			name: "a numbered stream is a row, never unrecorded",
			steps: []delta.RowDraftDelta{
				{TurnID: "T1", ID: "m1", Index: 1, Numbered: true, Text: "b"},
			},
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, lastWhole(NewDrafts(), tc.steps))
		})
	}
}

func TestRowDraftsOtherStreamsAppendAndReplace(t *testing.T) {
	drafts := NewDrafts()
	assert.Equal(t, "hm", observed(drafts, thought(0, "hm")))
	assert.Equal(t, "hmm", observed(drafts, thought(0, "m")))
	assert.Equal(t, "hmm\n\nso", observed(drafts, thought(1, "so")), "its blocks are paragraphs")

	diff := delta.RowDraftDelta{TurnID: "T1", ID: "T1", Kind: delta.KindDiff, Replace: true, Text: "+a"}
	observed(drafts, diff)
	diff.Text = "+b"
	assert.Equal(t, "+b", observed(drafts, diff), "a whole restatement replaces the stream")
}

func TestRowDraftsUnrecordedIsWhatNoRowHolds(t *testing.T) {
	drafts := NewDrafts()
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "b", Text: "second"})
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "a", Text: "first"})
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "n", Numbered: true, Text: "a row"})
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T2", ID: "c", Text: "another turn"})
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "e", Text: ""})
	drafts.Observe(TestChat, "run-2", delta.RowDraftDelta{TurnID: "T1", ID: "d", Text: "another runner"})
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{
		TurnID: "T1", ID: "r", Kind: delta.KindReasoning, Text: "thought",
	})

	assert.Equal(t, []delta.RowDraftText{
		{TurnID: "T1", ID: "b", Text: "second"}, {TurnID: "T1", ID: "a", Text: "first"},
	}, drafts.Unrecorded(TestChat, "run-1", "T1", delta.KindAnswer), "in the order they were said")
	assert.Len(t, drafts.Unrecorded(TestChat, "run-1", "", delta.KindAnswer), 3)
	assert.Equal(t,
		[]delta.RowDraftText{{TurnID: "T1", ID: "r", Text: "thought"}},
		drafts.Unrecorded(TestChat, "run-1", "", delta.KindReasoning))
}

func TestRowDraftsForgetDropsWhatEnded(t *testing.T) {
	drafts := NewDrafts()
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "a", Text: "one"})
	drafts.Observe(TestChat, "run-1", delta.RowDraftDelta{TurnID: "T2", ID: "b", Text: "two"})
	drafts.Observe("chat-2", "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "c", Text: "elsewhere"})

	drafts.Forget(TestChat, "run-1", "T1")
	assert.Equal(t,
		[]delta.RowDraftText{{TurnID: "T2", ID: "b", Text: "two"}},
		drafts.Unrecorded(TestChat, "run-1", "", delta.KindAnswer))

	drafts.Forget(TestChat, "run-1", "")
	assert.Empty(t, drafts.Unrecorded(TestChat, "run-1", "", delta.KindAnswer))
	assert.Len(t, drafts.Snapshot("chat-2", ledger.State{}), 1)

	drafts.ForgetChat("chat-2")
	assert.Empty(t, drafts.Snapshot("chat-2", ledger.State{}))
}

func TestRowDraftsEachDeltaCarriesOnlyTheNewSuffix(t *testing.T) {
	drafts := NewDrafts()
	var got []session.FeedDelta
	for _, text := range []string{"a", "b", "c"} {
		frame := framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m1", Text: text})
		require.NotNil(t, frame)
		got = append(got, *frame)
	}
	think := framed(drafts, "run-1", delta.RowDraftDelta{
		TurnID: "T1", ID: "r1", Kind: delta.KindReasoning, Text: "hm",
	})
	paragraph := framed(drafts, "run-1", delta.RowDraftDelta{
		TurnID: "T1", ID: "r1", Kind: delta.KindReasoning, Index: 1, Text: "so",
	})

	assert.Equal(t, []session.FeedDelta{
		{ID: "m1", TurnID: "T1", Stream: delta.StreamAnswer, N: 1, Text: "a"},
		{ID: "m1", TurnID: "T1", Stream: delta.StreamAnswer, N: 2, Text: "b"},
		{ID: "m1", TurnID: "T1", Stream: delta.StreamAnswer, N: 3, Text: "c"},
	}, got, "the stream so far is a, ab, abc: each frame is what it added")
	assert.Equal(t, session.FeedDelta{ID: "r1", TurnID: "T1", Stream: delta.KindReasoning, N: 1, Text: "hm"}, *think)
	assert.Equal(t,
		session.FeedDelta{ID: "r1", TurnID: "T1", Stream: delta.KindReasoning, N: 2, Text: "\n\nso"}, *paragraph,
		"numbered per stream, and a new block is its separator too")
	assert.Nil(t, framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "n", Numbered: true, Text: "x"}),
		"a numbered increment is a row: the row frame carries it")
}

func TestRowDraftsRewriteThatDoesNotExtendIsAReplace(t *testing.T) {
	drafts := NewDrafts()
	diff := func(text string) *session.FeedDelta {
		return framed(drafts, "run-1", delta.RowDraftDelta{
			TurnID: "T1", ID: "T1", Kind: delta.KindDiff, Replace: true, Text: text,
		})
	}
	for _, text := range []string{"a", "ab", "abc"} {
		require.False(t, diff(text).Replace, "a restatement that extends the text is its suffix")
	}

	assert.Equal(t,
		&session.FeedDelta{ID: "T1", TurnID: "T1", Stream: delta.KindDiff, N: 4, Text: "xy", Replace: true},
		diff("xy"))
	assert.Nil(t, diff("xy"), "a restatement that changes nothing is no frame")
	assert.Equal(t, 5, diff("xyz").N)
}

func TestRowDraftsSnapshotHasOneReplacePerLiveStream(t *testing.T) {
	drafts := NewDrafts()
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m1", Text: "one"})
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m1", Text: " more"})
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "tool-1", Kind: delta.KindToolOutput, Text: "$ ls"})
	framed(drafts, "run-2", delta.RowDraftDelta{TurnID: "T1", Scope: "agent-1", ID: "m2", Text: "two"})
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "n", Numbered: true, Text: "a row holds this"})
	drafts.Observe("chat-2", "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m3", Text: "elsewhere"})

	assert.Equal(t, []session.FeedDelta{
		{ID: "m1", TurnID: "T1", Stream: delta.StreamAnswer, N: 2, Text: "one more", Replace: true},
		{ID: "tool-1", TurnID: "T1", Stream: delta.KindToolOutput, N: 1, Text: "$ ls", Replace: true},
		{ID: "m2", TurnID: "T1", Scope: "agent-1", Stream: delta.StreamAnswer, N: 1, Text: "two", Replace: true},
	}, drafts.Snapshot(TestChat, ledger.State{}), "in the order they began")
	assert.Empty(t, drafts.Snapshot("chat-3", ledger.State{}))
}

func TestRegression_RowDraftsSendsNoMoreOfAHugeOutputThanItsPreview(t *testing.T) {
	long := strings.Repeat("é line\n", 200_000)
	const limit = int(row.DetailPreview)
	cases := []struct {
		name  string
		steps []delta.RowDraftDelta
	}{
		{"an output that comes at once", []delta.RowDraftDelta{{ID: "t", Kind: delta.KindToolOutput, Text: long}}},
		{"an output that grows", []delta.RowDraftDelta{
			{ID: "t", Kind: delta.KindToolOutput, Text: long[:5000]},
			{ID: "t", Kind: delta.KindToolOutput, Text: long[5000:]},
			{ID: "t", Kind: delta.KindToolOutput, Text: long},
		}},
		{"a diff that is told again and again", []delta.RowDraftDelta{
			{ID: "t", Kind: delta.KindDiff, Replace: true, Text: long},
			{ID: "t", Kind: delta.KindDiff, Replace: true, Text: long + "+a"},
			{ID: "t", Kind: delta.KindDiff, Replace: true, Text: long + "+b"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			drafts := NewDrafts()
			sent := sentOf(drafts, tc.steps)
			assert.NotEmpty(t, sent)
			assert.LessOrEqual(t, len(sent), limit)
			assert.True(t, strings.HasPrefix(long, sent), "what is shown is how it begins")

			again := drafts.Snapshot(TestChat, ledger.State{})
			require.Len(t, again, 1)
			assert.LessOrEqual(t, len(again[0].Text), limit+len("[… 9999999 earlier bytes not shown]\n"))
		})
	}
}

func TestRowDraftsAnswerIsSentWholeHoweverLong(t *testing.T) {
	long := strings.Repeat("line\n", 20_000)

	assert.Equal(t, long, sentOf(NewDrafts(), []delta.RowDraftDelta{{ID: "m", Text: long}}))
}

func sentOf(
	drafts Drafts,
	steps []delta.RowDraftDelta,
) (
	sent string,
) {
	for _, step := range steps {
		if frame := framed(drafts, TestRunner, step); frame != nil {
			sent += frame.Text
		}
	}
	return sent
}

func lastWhole(
	drafts Drafts,
	steps []delta.RowDraftDelta,
) (
	whole string,
) {
	for _, step := range steps {
		whole = observed(drafts, step)
	}
	return whole
}

func thought(
	index int,
	text string,
) delta.RowDraftDelta {
	return delta.RowDraftDelta{TurnID: "T1", ID: "r1", Kind: delta.KindReasoning, Index: index, Text: text}
}
