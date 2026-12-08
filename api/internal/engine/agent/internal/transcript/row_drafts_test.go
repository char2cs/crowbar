package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const (
	testChat   = "chat-1"
	testRunner = "run-1"
)

func wholeOf(
	drafts *transcript.RowDrafts,
	delta transcript.RowDraftDelta,
) string {
	for _, text := range drafts.Unrecorded(testChat, testRunner, delta.TurnID, delta.Kind) {
		if text.ID == delta.ID && text.Scope == delta.Scope {
			return text.Text
		}
	}
	return ""
}

func observed(
	drafts *transcript.RowDrafts,
	delta transcript.RowDraftDelta,
) string {
	drafts.Observe(testChat, testRunner, delta)
	return wholeOf(drafts, delta)
}

func framed(
	drafts *transcript.RowDrafts,
	runnerID string,
	delta transcript.RowDraftDelta,
) *ledger.FeedDelta {
	return drafts.Observe(testChat, runnerID, delta)
}

func mustRow(
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	body any,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return row
}

func TestRowDraftsAnswerStreams(t *testing.T) {
	cases := []struct {
		name  string
		steps []transcript.RowDraftDelta
		want  string
	}{
		{
			name: "an unnumbered increment takes the next place",
			steps: []transcript.RowDraftDelta{
				{TurnID: "T1", ID: "m1", Text: "the "},
				{TurnID: "T1", ID: "m1", Text: "answer"},
			},
			want: "the answer",
		},
		{
			name: "a numbered stream is a row, never unrecorded",
			steps: []transcript.RowDraftDelta{
				{TurnID: "T1", ID: "m1", Index: 1, Numbered: true, Text: "b"},
			},
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, lastWhole(transcript.NewRowDrafts(), tc.steps))
		})
	}
}

func TestRowDraftsOtherStreamsAppendAndReplace(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	assert.Equal(t, "hm", observed(drafts, thought(0, "hm")))
	assert.Equal(t, "hmm", observed(drafts, thought(0, "m")))
	assert.Equal(t, "hmm\n\nso", observed(drafts, thought(1, "so")), "its blocks are paragraphs")

	diff := transcript.RowDraftDelta{TurnID: "T1", ID: "T1", Kind: transcript.KindDiff, Replace: true, Text: "+a"}
	observed(drafts, diff)
	diff.Text = "+b"
	assert.Equal(t, "+b", observed(drafts, diff), "a whole restatement replaces the stream")
}

func TestRowDraftsUnrecordedIsWhatNoRowHolds(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "b", Text: "second"})
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "a", Text: "first"})
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "n", Numbered: true, Text: "a row"})
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T2", ID: "c", Text: "another turn"})
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "e", Text: ""})
	drafts.Observe(testChat, "run-2", transcript.RowDraftDelta{TurnID: "T1", ID: "d", Text: "another runner"})
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{
		TurnID: "T1", ID: "r", Kind: transcript.KindReasoning, Text: "thought",
	})

	assert.Equal(t, []transcript.RowDraftText{
		{TurnID: "T1", ID: "b", Text: "second"}, {TurnID: "T1", ID: "a", Text: "first"},
	}, drafts.Unrecorded(testChat, "run-1", "T1", transcript.KindAnswer), "in the order they were said")
	assert.Len(t, drafts.Unrecorded(testChat, "run-1", "", transcript.KindAnswer), 3)
	assert.Equal(t,
		[]transcript.RowDraftText{{TurnID: "T1", ID: "r", Text: "thought"}},
		drafts.Unrecorded(testChat, "run-1", "", transcript.KindReasoning))
}

func TestRowDraftsForgetDropsWhatEnded(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "a", Text: "one"})
	drafts.Observe(testChat, "run-1", transcript.RowDraftDelta{TurnID: "T2", ID: "b", Text: "two"})
	drafts.Observe("chat-2", "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "c", Text: "elsewhere"})

	drafts.Forget(testChat, "run-1", "T1")
	assert.Equal(t,
		[]transcript.RowDraftText{{TurnID: "T2", ID: "b", Text: "two"}},
		drafts.Unrecorded(testChat, "run-1", "", transcript.KindAnswer))

	drafts.Forget(testChat, "run-1", "")
	assert.Empty(t, drafts.Unrecorded(testChat, "run-1", "", transcript.KindAnswer))
	assert.Len(t, drafts.Snapshot("chat-2", ledger.State{}), 1)

	drafts.ForgetChat("chat-2")
	assert.Empty(t, drafts.Snapshot("chat-2", ledger.State{}))
}

func TestRowDraftsEachDeltaCarriesOnlyTheNewSuffix(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	var got []ledger.FeedDelta
	for _, text := range []string{"a", "b", "c"} {
		frame := framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "m1", Text: text})
		require.NotNil(t, frame)
		got = append(got, *frame)
	}
	think := framed(drafts, "run-1", transcript.RowDraftDelta{
		TurnID: "T1", ID: "r1", Kind: transcript.KindReasoning, Text: "hm",
	})
	paragraph := framed(drafts, "run-1", transcript.RowDraftDelta{
		TurnID: "T1", ID: "r1", Kind: transcript.KindReasoning, Index: 1, Text: "so",
	})

	assert.Equal(t, []ledger.FeedDelta{
		{ID: "m1", TurnID: "T1", Stream: transcript.StreamAnswer, N: 1, Text: "a"},
		{ID: "m1", TurnID: "T1", Stream: transcript.StreamAnswer, N: 2, Text: "b"},
		{ID: "m1", TurnID: "T1", Stream: transcript.StreamAnswer, N: 3, Text: "c"},
	}, got, "the stream so far is a, ab, abc: each frame is what it added")
	assert.Equal(t, ledger.FeedDelta{ID: "r1", TurnID: "T1", Stream: transcript.KindReasoning, N: 1, Text: "hm"}, *think)
	assert.Equal(t,
		ledger.FeedDelta{ID: "r1", TurnID: "T1", Stream: transcript.KindReasoning, N: 2, Text: "\n\nso"}, *paragraph,
		"numbered per stream, and a new block is its separator too")
	assert.Nil(t, framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "n", Numbered: true, Text: "x"}),
		"a numbered increment is a row: the row frame carries it")
}

func TestRowDraftsRewriteThatDoesNotExtendIsAReplace(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	diff := func(text string) *ledger.FeedDelta {
		return framed(drafts, "run-1", transcript.RowDraftDelta{
			TurnID: "T1", ID: "T1", Kind: transcript.KindDiff, Replace: true, Text: text,
		})
	}
	for _, text := range []string{"a", "ab", "abc"} {
		require.False(t, diff(text).Replace, "a restatement that extends the text is its suffix")
	}

	assert.Equal(t,
		&ledger.FeedDelta{ID: "T1", TurnID: "T1", Stream: transcript.KindDiff, N: 4, Text: "xy", Replace: true},
		diff("xy"))
	assert.Nil(t, diff("xy"), "a restatement that changes nothing is no frame")
	assert.Equal(t, 5, diff("xyz").N)
}

func TestRowDraftsSnapshotHasOneReplacePerLiveStream(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "m1", Text: "one"})
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "m1", Text: " more"})
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "tool-1", Kind: transcript.KindToolOutput, Text: "$ ls"})
	framed(drafts, "run-2", transcript.RowDraftDelta{TurnID: "T1", Scope: "agent-1", ID: "m2", Text: "two"})
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "n", Numbered: true, Text: "a row holds this"})
	drafts.Observe("chat-2", "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "m3", Text: "elsewhere"})

	assert.Equal(t, []ledger.FeedDelta{
		{ID: "m1", TurnID: "T1", Stream: transcript.StreamAnswer, N: 2, Text: "one more", Replace: true},
		{ID: "tool-1", TurnID: "T1", Stream: transcript.KindToolOutput, N: 1, Text: "$ ls", Replace: true},
		{ID: "m2", TurnID: "T1", Scope: "agent-1", Stream: transcript.StreamAnswer, N: 1, Text: "two", Replace: true},
	}, drafts.Snapshot(testChat, ledger.State{}), "in the order they began")
	assert.Empty(t, drafts.Snapshot("chat-3", ledger.State{}))
}

func lastWhole(
	drafts *transcript.RowDrafts,
	steps []transcript.RowDraftDelta,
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
) transcript.RowDraftDelta {
	return transcript.RowDraftDelta{TurnID: "T1", ID: "r1", Kind: transcript.KindReasoning, Index: index, Text: text}
}
