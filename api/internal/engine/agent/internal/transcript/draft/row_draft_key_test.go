package draft_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
)

func TestRowDraftsDropRecordedLetsGoOfWhatTheStateHolds(t *testing.T) {
	drafts := draftfix.NewDrafts()
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m1", Text: "hel"})
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m2", Text: "going"})
	state := modelledger.State{}
	state.Apply(mustRow(t, ledger.KindAssistantText, "T1", ledger.AssistantText{
		MessageID: "m1", Index: ledger.IndexComplete, Text: "hello",
	}))

	assert.Len(t, drafts.Snapshot(draftfix.TestChat, modelledger.State{}), 2, "the buffer still holds both")
	assert.Len(t, drafts.Snapshot(draftfix.TestChat, state), 1, "a recorded stream leaves the snapshot")

	drafts.DropRecorded(draftfix.TestChat, "run-2", state)
	assert.Len(t, drafts.Unrecorded(draftfix.TestChat, "run-1", "", delta.KindAnswer), 2, "another runner's drop keeps them")

	drafts.DropRecorded(draftfix.TestChat, "run-1", state)
	remaining := drafts.Unrecorded(draftfix.TestChat, "run-1", "", delta.KindAnswer)
	require.Len(t, remaining, 1)
	assert.Equal(t, "m2", remaining[0].ID)
}

func TestRowDraftsFinishedToolOutputLeavesTheSnapshot(t *testing.T) {
	drafts := draftfix.NewDrafts()
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "tool-1", Kind: delta.KindToolOutput, Text: "$ ls"})
	state := modelledger.State{}
	require.Len(t, drafts.Snapshot(draftfix.TestChat, state), 1)

	state.Apply(mustRow(t, modelledger.KindToolCall, "T1", session.ToolCall{ToolID: "tool-1", Phase: session.ToolPost}))

	assert.Empty(t, drafts.Snapshot(draftfix.TestChat, state), "the call's result row holds its whole output")
	drafts.DropRecorded(draftfix.TestChat, "run-1", state)
	assert.Empty(t, drafts.Unrecorded(draftfix.TestChat, "run-1", "", delta.KindToolOutput), "and the buffer lets it go")
}
