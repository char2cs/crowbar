package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestRowDraftsDropRecordedLetsGoOfWhatTheStateHolds(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "m1", Text: "hel"})
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "m2", Text: "going"})
	state := ledger.State{}
	state.Apply(mustRow(t, ledger.KindAssistantText, "T1", ledger.AssistantText{
		MessageID: "m1", Index: ledger.IndexComplete, Text: "hello",
	}))

	assert.Len(t, drafts.Snapshot(testChat, ledger.State{}), 2, "the buffer still holds both")
	assert.Len(t, drafts.Snapshot(testChat, state), 1, "a recorded stream leaves the snapshot")

	drafts.DropRecorded(testChat, "run-2", state)
	assert.Len(t, drafts.Unrecorded(testChat, "run-1", "", transcript.KindAnswer), 2, "another runner's drop keeps them")

	drafts.DropRecorded(testChat, "run-1", state)
	remaining := drafts.Unrecorded(testChat, "run-1", "", transcript.KindAnswer)
	require.Len(t, remaining, 1)
	assert.Equal(t, "m2", remaining[0].ID)
}

func TestRowDraftsFinishedToolOutputLeavesTheSnapshot(t *testing.T) {
	drafts := transcript.NewRowDrafts()
	framed(drafts, "run-1", transcript.RowDraftDelta{TurnID: "T1", ID: "tool-1", Kind: transcript.KindToolOutput, Text: "$ ls"})
	state := ledger.State{}
	require.Len(t, drafts.Snapshot(testChat, state), 1)

	state.Apply(mustRow(t, ledger.KindToolCall, "T1", ledger.ToolCall{ToolID: "tool-1", Phase: ledger.ToolPost}))

	assert.Empty(t, drafts.Snapshot(testChat, state), "the call's result row holds its whole output")
	drafts.DropRecorded(testChat, "run-1", state)
	assert.Empty(t, drafts.Unrecorded(testChat, "run-1", "", transcript.KindToolOutput), "and the buffer lets it go")
}
