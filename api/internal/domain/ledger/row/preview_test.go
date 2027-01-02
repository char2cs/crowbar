package row_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

func TestPreview_CutsABulkyBodyFieldAtALineAndNamesIt(t *testing.T) {
	diff := strings.Repeat("+a line of a diff\n", 1000)
	entry, err := row.NewRow(row.KindToolCall, "T1", "", tool.Call{
		ToolID: "t1", Phase: tool.Post, Name: "edit", Diff: diff, Output: "ok",
	})
	require.NoError(t, err)
	entry.Seq = 7

	got := row.Preview(entry, previewCaps(1024))

	assert.Equal(t, []string{"diff"}, got.Trimmed)
	body, err := row.DecodeBody[tool.Call](got)
	require.NoError(t, err)
	assert.LessOrEqual(t, len(body.Diff), 1024)
	assert.True(t, strings.HasSuffix(body.Diff, "\n"), "cut on a whole line")
	assert.True(t, strings.HasPrefix(diff, body.Diff))
	assert.Equal(t, "ok", body.Output, "the fields it does not cut are as they were")
	assert.Equal(t, "edit", body.Name)
	assert.Equal(t, int64(7), got.Seq)
	assert.Less(t, len(got.Body), len(entry.Body)/4)
}

func TestPreview_LeavesASmallRowAndTheLedgerRowAlone(t *testing.T) {
	entry, err := row.NewRow(row.KindReasoning, "T1", "", message.Reasoning{Text: "short"})
	require.NoError(t, err)
	assert.Equal(t, entry, row.Preview(entry, previewCaps(1024)))

	bulky, err := row.NewRow(row.KindReasoning, "T1", "", message.Reasoning{Text: strings.Repeat("é", 2000)})
	require.NoError(t, err)
	before := string(bulky.Body)
	got := row.Preview(bulky, previewCaps(1001))
	assert.Equal(t, before, string(bulky.Body), "a preview is a copy")
	body, err := row.DecodeBody[message.Reasoning](got)
	require.NoError(t, err)
	assert.Equal(t, strings.ToValidUTF8(body.Text, ""), body.Text, "never inside a rune")
	assert.Equal(t, []string{"text"}, got.Trimmed)
}

func TestPreview_KeepsAMessageWholeUpToItsOwnCap(t *testing.T) {
	entry, err := row.NewRow(row.KindAssistantText, "T1", "", message.AssistantText{
		MessageID: "m", Index: message.IndexComplete, Text: strings.Repeat("word ", 5000),
	})
	require.NoError(t, err)
	assert.Equal(t, entry, row.Preview(entry, row.PreviewCaps{Detail: 1024, Message: 1 << 16}))
}

func TestRegression_PreviewCutsAHugeMessage(t *testing.T) {
	cases := []struct {
		name string
		kind row.Kind
		body any
		cut  []string
	}{
		{"an answer", row.KindAssistantText, message.AssistantText{MessageID: "m", Text: strings.Repeat("line\n", 5000)}, []string{"text"}},
		{"a prompt", row.KindUserMessage, prompt.UserMessage{RequestID: "r", Text: strings.Repeat("line\n", 5000), Dispatch: strings.Repeat("line\n", 5000)}, []string{"text", "dispatch"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, "T1", "", tc.body)
			require.NoError(t, err)

			got := row.Preview(entry, row.PreviewCaps{Detail: 10, Message: 1024})

			assert.Equal(t, tc.cut, got.Trimmed)
			assert.Less(t, len(got.Body), 4096)
		})
	}
}

func TestRegression_PreviewCutsABulkyToolOutput(t *testing.T) {
	entry, err := row.NewRow(row.KindToolCall, "T1", "", tool.Call{
		ToolID: "t1", Phase: tool.Post, Output: strings.Repeat("out line\n", 1000),
	})
	require.NoError(t, err)

	got := row.Preview(entry, previewCaps(1024))

	assert.Equal(t, []string{"output"}, got.Trimmed)
	body, err := row.DecodeBody[tool.Call](got)
	require.NoError(t, err)
	assert.LessOrEqual(t, len(body.Output), 1024)
}

func previewCaps(detail int64) row.PreviewCaps { return row.PreviewCaps{Detail: detail} }

func TestPreview_EndsAtALineOrAtAWord(t *testing.T) {
	const limit = 1024
	prose := strings.Repeat("some words that were said ", 100)
	endless := strings.Repeat("y", 4*limit)
	cases := []struct {
		name    string
		text    string
		ends    string
		atLeast int
	}{
		{"prose in paragraphs", strings.Repeat("a line that was said\n\n", 200), "\n", limit - 30},
		{"one long paragraph", prose, " ", limit - 30},
		{"a title over one long paragraph", "# A title\n\n" + prose, " ", limit - 30},
		{"code", "```go\n" + strings.Repeat("\treturn run(ctx, step)\n", 200), "step)\n", limit - 30},
		{"a table", "| a | b |\n| --- | --- |\n" + strings.Repeat("| one cell | another |\n", 200), "|\n", limit - 30},
		{"a word without an end", endless, "y", limit},
		{"a few words before a word without an end", "a few words " + endless, "y", limit},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(row.KindAssistantText, "T1", "", message.AssistantText{MessageID: "m", Text: tc.text})
			require.NoError(t, err)

			body, err := row.DecodeBody[message.AssistantText](row.Preview(entry, row.PreviewCaps{Message: limit}))

			require.NoError(t, err)
			assert.True(t, strings.HasPrefix(tc.text, body.Text))
			assert.True(t, strings.HasSuffix(body.Text, tc.ends), "ends in %q", body.Text[len(body.Text)-10:])
			assert.GreaterOrEqual(t, len(body.Text), tc.atLeast)
			assert.LessOrEqual(t, len(body.Text), limit)
		})
	}
}
