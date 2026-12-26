package draft_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/draft"
)

func TestRowDraftsDropRecordedLetsGoOfWhatTheStateHolds(t *testing.T) {
	drafts := NewDrafts()
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m1", Text: "hel"})
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "m2", Text: "going"})
	state := modelledger.State{}
	state.Apply(mustRow(t, ledgerrow.KindAssistantText, "T1", ledgermessage.AssistantText{
		MessageID: "m1", Index: ledgermessage.IndexComplete, Text: "hello",
	}))

	assert.Len(t, drafts.Snapshot(TestChat, modelledger.State{}), 2, "the buffer still holds both")
	assert.Len(t, drafts.Snapshot(TestChat, state), 1, "a recorded stream leaves the snapshot")

	drafts.DropRecorded(TestChat, "run-2", state)
	assert.Len(t, drafts.Unrecorded(TestChat, "run-1", "", delta.KindAnswer), 2, "another runner's drop keeps them")

	drafts.DropRecorded(TestChat, "run-1", state)
	remaining := drafts.Unrecorded(TestChat, "run-1", "", delta.KindAnswer)
	require.Len(t, remaining, 1)
	assert.Equal(t, "m2", remaining[0].ID)
}

func TestRowDraftsFinishedToolOutputLeavesTheSnapshot(t *testing.T) {
	drafts := NewDrafts()
	framed(drafts, "run-1", delta.RowDraftDelta{TurnID: "T1", ID: "tool-1", Kind: delta.KindToolOutput, Text: "$ ls"})
	state := modelledger.State{}
	require.Len(t, drafts.Snapshot(TestChat, state), 1)

	state.Apply(mustRow(t, modelledger.KindToolCall, "T1", session.ToolCall{ToolID: "tool-1", Phase: session.ToolPost}))

	assert.Empty(t, drafts.Snapshot(TestChat, state), "the call's result row holds its whole output")
	drafts.DropRecorded(TestChat, "run-1", state)
	assert.Empty(t, drafts.Unrecorded(TestChat, "run-1", "", delta.KindToolOutput), "and the buffer lets it go")
}

const (
	TestChat   = "chat-1"
	TestRunner = "run-1"
)

type Drafts struct {
	draft.Observing
	draft.Retiring
}

func NewDrafts() Drafts {
	observing, retiring := draft.NewRowDrafts()
	return Drafts{Observing: observing, Retiring: retiring}
}
