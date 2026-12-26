package transcript_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

func TestHeldScope_ChildFramesBeforeTheBindAreHeldThenDrained(
	t *testing.T,
) {
	f := ApiChild(t)

	f.Api(t, canonical.Event{Kind: canonical.HookSessionStart, SessionID: "child"})
	f.Api(t, ChildTool("c1"))
	assert.Empty(t, f.Turns.Started, "a child's thread start never rebinds the chat")
	conv, ok := f.State(t).Conversation(TestProvider)
	require.True(t, ok)
	assert.Equal(t, "main", conv.SessionID)

	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))

	rows := f.Rows()
	last := rows[len(rows)-1]
	assert.Equal(t, ledger.KindToolCall, last.Kind)
	assert.Equal(t, "child", last.Scope, "the held frame is drained into its scope on the bind")
	assert.Zero(t, f.UnclaimedCount(t))
	notRecorded, err := f.Ledger.DeadLetterCount(t.Context(), "not_recorded")
	require.NoError(t, err)
	assert.Zero(t, notRecorded, "a child's thread start says nothing new: acknowledged, no row")
	assert.True(t, f.State(t).ScopeWaits("child"))

	f.Api(t, canonical.Event{Kind: canonical.HookTurnStop, SessionID: "main", TurnID: "pt-1"})
	assert.True(t, f.State(t).Busy(), "a backgrounded subagent keeps the chat working")
	f.Api(t, canonical.Event{Kind: canonical.HookTurnStop, SessionID: "child", Message: "done"})
	assert.False(t, f.State(t).Busy())
}

func TestHeldScope_HeldFramesTheParentTurnsEndLeavesAreDeadLettered(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, ChildTool("c1"))

	f.Api(t, canonical.Event{Kind: canonical.HookTurnStop, SessionID: "main", TurnID: "pt-1"})

	assert.Equal(t, 1, f.UnclaimedCount(t))
	assert.False(t, f.State(t).Busy(), "the spawn nothing bound is abandoned with its turn")
	_, _, err := f.DispatchRaw(t, ChildTool("c2"), []byte(`{}`), model.ChannelAPI)
	require.ErrorIs(t, err, deadletter.ErrForeignConversation, "with nothing starting, another session is foreign")
}

func TestHeldScope_AnAskOfAnUnboundConversationIsNeverHeld(
	t *testing.T,
) {
	f := ApiChild(t)

	_, _, err := f.DispatchRaw(t, canonical.Event{
		Kind: canonical.HookPermission, SessionID: "child",
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash"},
	}, []byte(`{}`), model.ChannelAPI)

	require.ErrorIs(t, err, deadletter.ErrForeignConversation, "its sender waits on an answer a hold could never give")
}

func TestHeldScope_ALateTurnEndLeavesTheRunningTurnsHeldFrames(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, ChildTool("c1"))

	f.Api(t, canonical.Event{Kind: canonical.HookTurnStop, SessionID: "main", TurnID: "pt-0"})
	_, running := f.State(t).RunningTurn()
	require.True(t, running, "precondition: the late end closed nothing")
	assert.Zero(t, f.UnclaimedCount(t))

	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))

	assert.Len(t, ChildToolIDs(t, f), 1)
}

func handBack(
	scope string,
	result string,
) canonical.Event {
	return canonical.Event{
		Kind: canonical.HookSubagentResult, SessionID: "main", TurnID: "pt-2",
		Subagent: &subagent.Event{ID: scope, Result: result},
	}
}

func TestHeldScope_AHandBackBeforeItsBindLandsInTheBoundSubagent(
	t *testing.T,
) {
	f := ApiChild(t)
	other := SpawnOn(canonical.HookToolPre, "")
	other.Tool.ID = "call-2"
	f.Api(t, other)

	f.Api(t, handBack("child", "found it"))

	_, recorded := f.State(t).SubagentOf("child")
	assert.False(t, recorded, "held until the call that spawned it binds")
	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))
	child, ok := f.State(t).SubagentOf("child")
	require.True(t, ok)
	assert.Equal(t, "call-1", child.SpawnToolID, "the spawn and the hand-back are one subagent")
	assert.Equal(t, "found it", child.Result)
	assert.Zero(t, f.UnclaimedCount(t))
}

func TestHeldScope_AHeldHandBackNothingBindsIsRecorded(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, handBack("child", "found it"))

	f.Api(t, canonical.Event{Kind: canonical.HookTurnStop, SessionID: "main", TurnID: "pt-1"})

	child, ok := f.State(t).SubagentOf("child")
	require.True(t, ok)
	assert.Equal(t, "found it", child.Result)
	assert.Zero(t, f.UnclaimedCount(t))
}

func exitRunner(
	t *testing.T,
	f *IngestFixture,
) {
	t.Helper()
	_, _, err := f.Ledger.Do(t.Context(), TestChat, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return runner.Exit(st, runner.Exited{RunnerID: TestRunner, Reason: "exited"}, prompt.ReasonRunnerExited)
	})
	require.NoError(t, err)
}

func TestHeldScope_AHeldHandBackIsRecordedWhenItsRunnerExits(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, handBack("child", "found it"))
	exitRunner(t, f)

	f.Ingest.Retire(t.Context(), TestChat, TestRunner)

	child, ok := f.State(t).SubagentOf("child")
	require.True(t, ok)
	assert.Equal(t, "found it", child.Result)
	assert.Zero(t, f.UnclaimedCount(t))
}

func TestHeldScope_ARunnersExitDeadLettersItsHeldFrames(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, ChildTool("c1"))

	f.Ingest.Retire(t.Context(), TestChat, TestRunner)

	assert.Equal(t, 1, f.UnclaimedCount(t))
}

func TestHeldScope_ADrainedFrameThatCannotBeRecordedIsDeadLetteredWithItsReason(
	t *testing.T,
) {
	f := ApiChild(t)
	f.Api(t, canonical.Event{Kind: canonical.HookTelemetry, SessionID: "child"})

	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))

	assert.Equal(t, 0, f.UnclaimedCount(t))
}

func TestHeldScope_AFullChatDeadLettersItsOldestHeldFrame(
	t *testing.T,
) {
	f := ApiChild(t)
	for i := range 257 {
		f.Api(t, ChildTool(fmt.Sprintf("c%d", i)))
	}

	assert.Equal(t, 1, f.UnclaimedCount(t))
	f.Api(t, SpawnOn(canonical.HookToolPost, "child"))
	drained := ChildToolIDs(t, f)
	require.Len(t, drained, 256)
	assert.Equal(t, "c1", drained[0], "the oldest went first, the rest in arrival order")
}
