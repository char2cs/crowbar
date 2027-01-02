package conversation_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type entry struct {
	kind  row.Kind
	scope string
	body  map[string]any
}

func rowsOf(
	t *testing.T,
	entries []entry,
) (
	rows []row.Row,
) {
	t.Helper()
	rows = make([]row.Row, 0, len(entries))
	for i, one := range entries {
		r, err := row.NewRow(one.kind, "T1", one.scope, one.body)
		require.NoError(t, err)
		r.Seq = int64(i + 1)
		rows = append(rows, r)
	}
	return rows
}

func carried(
	rows []row.Row,
	from int,
	open ...conversation.Key,
) (
	seqs []int64,
	trail *conversation.Trail,
) {
	trail = conversation.NewTrail(open, nil)
	for _, r := range slices.Backward(rows[from:]) {
		trail.Follow(r)
	}
	for _, r := range slices.Backward(rows[:from]) {
		if !trail.Wants(r) {
			continue
		}
		trail.Follow(r)
		seqs = append(seqs, r.Seq)
	}
	return seqs, trail
}

func TestTrail_FindsTheRowsAWindowHangsOn(t *testing.T) {
	turn := []entry{
		{row.KindUserMessage, "", map[string]any{"requestId": "r"}},
		{row.KindTurnStarted, "", map[string]any{"requestId": "r"}},
	}
	noise := entry{row.KindReasoning, "", map[string]any{"text": "hm"}}
	cases := []struct {
		name   string
		before []entry
		within entry
		want   []int64
	}{
		{"a turn cut in the middle brings its start and its prompt", []entry{noise}, noise, []int64{2, 1}},
		{
			"a finished call brings its beginning",
			[]entry{{row.KindToolCall, "", map[string]any{"toolId": "a", "phase": "pre"}}, {row.KindToolCall, "", map[string]any{"toolId": "b", "phase": "pre"}}},
			entry{row.KindToolCall, "", map[string]any{"toolId": "a", "phase": "post"}},
			[]int64{3, 2, 1},
		},
		{
			"a resolved question brings the question and the call it was about",
			[]entry{{row.KindToolCall, "", map[string]any{"toolId": "a", "phase": "pre"}}, {row.KindAsk, "", map[string]any{"askId": "q", "toolId": "a"}}},
			entry{row.KindAskResolved, "", map[string]any{"askId": "q"}},
			[]int64{4, 3, 2, 1},
		},
		{
			"a subagent's own row brings its card, back to the call that spawned it",
			[]entry{
				{row.KindToolCall, "", map[string]any{"toolId": "s", "phase": "pre"}},
				{row.KindSubagent, "A", map[string]any{"phase": "start"}},
				{row.KindSubagent, "A", map[string]any{"phase": "bound", "spawnToolId": "s"}},
			},
			entry{row.KindReasoning, "A", map[string]any{"text": "hm"}},
			[]int64{5, 4, 3, 2, 1},
		},
		{
			"a shell's end brings its start",
			[]entry{{row.KindShell, "", map[string]any{"shellId": "x", "phase": "start"}}, noise},
			entry{row.KindShell, "", map[string]any{"shellId": "x", "phase": "end"}},
			[]int64{3, 2, 1},
		},
		{
			"a changed step brings the plan back to its last restatement",
			[]entry{
				{row.KindPlan, "", map[string]any{"op": "upsert"}},
				{row.KindPlan, "", map[string]any{"op": "replace"}},
				{row.KindPlan, "", map[string]any{"op": "upsert"}},
			},
			entry{row.KindPlan, "", map[string]any{"op": "upsert"}},
			[]int64{5, 4, 2, 1},
		},
		{
			"an answer does not bring the parts of it that came before",
			[]entry{{row.KindAssistantText, "", map[string]any{"messageId": "m", "index": 0}}},
			entry{row.KindAssistantText, "", map[string]any{"messageId": "m", "index": 1}},
			[]int64{2, 1},
		},
		{
			"an answer that restates another brings the other",
			[]entry{{row.KindAssistantText, "", map[string]any{"messageId": "n"}}},
			entry{row.KindAssistantText, "", map[string]any{"messageId": "m", "reply": "n"}},
			[]int64{3, 2, 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := rowsOf(t, append(append(slices.Clone(turn), tc.before...), tc.within))

			got, _ := carried(rows, len(rows)-1)

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTrail_IsCompleteOnceNothingIsMissing(t *testing.T) {
	rows := rowsOf(t, []entry{
		{row.KindShell, "", map[string]any{"shellId": "x", "phase": "start"}},
		{row.KindUserMessage, "", map[string]any{"requestId": "r"}},
		{row.KindTurnStarted, "", map[string]any{"requestId": "r"}},
		{row.KindReasoning, "", map[string]any{"text": "hm"}},
	})

	_, whole := carried(rows, 1)
	got, open := carried(rows, 1, conversation.ShellKey("x"))

	assert.True(t, whole.Complete(), "a whole turn hangs on nothing before it")
	assert.Equal(t, []int64{1}, got, "what is open now is wanted wherever it began")
	assert.False(t, open.Complete(), "the turn of that shell has no start here")
	assert.Equal(t, []string{"T1"}, open.Turns())
}
