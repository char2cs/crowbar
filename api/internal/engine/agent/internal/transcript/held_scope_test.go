package transcript_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func apiChild(
	t *testing.T,
) (
	f *ingestFixture,
) {
	t.Helper()
	f = newIngestFixture(t)
	bindMain(t, f)
	f.api(t, canonical.Event{Kind: hook.UserPrompt, SessionID: "main", Message: "delegate", TurnID: "pt-1"})
	f.api(t, spawnOn(hook.ToolPre, ""))
	return f
}

func (f *ingestFixture) api(
	t *testing.T,
	ev canonical.Event,
) {
	t.Helper()
	f.dispatchOn(t, session.ChannelAPI, ev)
}

func spawnOn(
	kind string,
	scope string,
) canonical.Event {
	ev := spawnCall(kind, scope)
	ev.SessionID = "main"
	return ev
}

func childTool(
	id string,
) canonical.Event {
	return canonical.Event{
		Kind: hook.ToolPre, SessionID: "child", Tool: &tool.Event{ID: id, Name: "Bash"},
	}
}

func (f *ingestFixture) unclaimedCount(
	t *testing.T,
) int {
	t.Helper()
	n, err := f.ledger.DeadLetterCount(t.Context(), "unclaimed_scope")
	require.NoError(t, err)
	return n
}

func TestHeldScope_ChildFramesBeforeTheBindAreHeldThenDrained(
	t *testing.T,
) {
	f := apiChild(t)

	f.api(t, canonical.Event{Kind: hook.SessionStart, SessionID: "child"})
	f.api(t, childTool("c1"))
	assert.Empty(t, f.turns.started, "a child's thread start never rebinds the chat")
	conv, ok := f.state(t).Conversation(testProvider)
	require.True(t, ok)
	assert.Equal(t, "main", conv.SessionID)

	f.api(t, spawnOn(hook.ToolPost, "child"))

	rows := f.rows()
	last := rows[len(rows)-1]
	assert.Equal(t, ledger.KindToolCall, last.Kind)
	assert.Equal(t, "child", last.Scope, "the held frame is drained into its scope on the bind")
	assert.Zero(t, f.unclaimedCount(t))
	notRecorded, err := f.ledger.DeadLetterCount(t.Context(), "not_recorded")
	require.NoError(t, err)
	assert.Zero(t, notRecorded, "a child's thread start says nothing new: acknowledged, no row")
	assert.True(t, f.state(t).ScopeWaits("child"))

	f.api(t, canonical.Event{Kind: hook.TurnStop, SessionID: "main", TurnID: "pt-1"})
	assert.True(t, f.state(t).Busy(), "a backgrounded subagent keeps the chat working")
	f.api(t, canonical.Event{Kind: hook.TurnStop, SessionID: "child", Message: "done"})
	assert.False(t, f.state(t).Busy())
}

func TestHeldScope_HeldFramesTheParentTurnsEndLeavesAreDeadLettered(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, childTool("c1"))

	f.api(t, canonical.Event{Kind: hook.TurnStop, SessionID: "main", TurnID: "pt-1"})

	assert.Equal(t, 1, f.unclaimedCount(t))
	assert.False(t, f.state(t).Busy(), "the spawn nothing bound is abandoned with its turn")
	_, _, err := f.dispatchRaw(t, childTool("c2"), []byte(`{}`), session.ChannelAPI)
	require.ErrorIs(t, err, transcript.ErrForeignConversation, "with nothing starting, another session is foreign")
}

func TestHeldScope_AnAskOfAnUnboundConversationIsNeverHeld(
	t *testing.T,
) {
	f := apiChild(t)

	_, _, err := f.dispatchRaw(t, canonical.Event{
		Kind: hook.Permission, SessionID: "child",
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "Bash"},
	}, []byte(`{}`), session.ChannelAPI)

	require.ErrorIs(t, err, transcript.ErrForeignConversation, "its sender waits on an answer a hold could never give")
}

func TestHeldScope_ALateTurnEndLeavesTheRunningTurnsHeldFrames(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, childTool("c1"))

	f.api(t, canonical.Event{Kind: hook.TurnStop, SessionID: "main", TurnID: "pt-0"})
	_, running := f.state(t).RunningTurn()
	require.True(t, running, "precondition: the late end closed nothing")
	assert.Zero(t, f.unclaimedCount(t))

	f.api(t, spawnOn(hook.ToolPost, "child"))

	assert.Len(t, childToolIDs(t, f), 1)
}

func childToolIDs(
	t *testing.T,
	f *ingestFixture,
) (
	ids []string,
) {
	t.Helper()
	for _, r := range f.rows() {
		if r.Kind == ledger.KindToolCall && r.Scope == "child" {
			ids = append(ids, bodyOf[ledger.ToolCall](t, r).ToolID)
		}
	}
	return ids
}

func handBack(
	scope string,
	result string,
) canonical.Event {
	return canonical.Event{
		Kind: hook.SubagentResult, SessionID: "main", TurnID: "pt-2",
		Subagent: &subagent.Event{ID: scope, Result: result},
	}
}

func TestHeldScope_AHandBackBeforeItsBindLandsInTheBoundSubagent(
	t *testing.T,
) {
	f := apiChild(t)
	other := spawnOn(hook.ToolPre, "")
	other.Tool.ID = "call-2"
	f.api(t, other)

	f.api(t, handBack("child", "found it"))

	_, recorded := f.state(t).SubagentOf("child")
	assert.False(t, recorded, "held until the call that spawned it binds")
	f.api(t, spawnOn(hook.ToolPost, "child"))
	child, ok := f.state(t).SubagentOf("child")
	require.True(t, ok)
	assert.Equal(t, "call-1", child.SpawnToolID, "the spawn and the hand-back are one subagent")
	assert.Equal(t, "found it", child.Result)
	assert.Zero(t, f.unclaimedCount(t))
}

func TestHeldScope_AHeldHandBackNothingBindsIsRecorded(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, handBack("child", "found it"))

	f.api(t, canonical.Event{Kind: hook.TurnStop, SessionID: "main", TurnID: "pt-1"})

	child, ok := f.state(t).SubagentOf("child")
	require.True(t, ok)
	assert.Equal(t, "found it", child.Result)
	assert.Zero(t, f.unclaimedCount(t))
}

func exitRunner(
	t *testing.T,
	f *ingestFixture,
) {
	t.Helper()
	_, _, err := f.ledger.Do(t.Context(), testChat, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.Exit(st, ledger.RunnerExited{RunnerID: testRunner, Reason: "exited"}, ledger.ReasonRunnerExited)
	})
	require.NoError(t, err)
}

func TestHeldScope_AHeldHandBackIsRecordedWhenItsRunnerExits(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, handBack("child", "found it"))
	exitRunner(t, f)

	f.ingest.Retire(t.Context(), testChat, testRunner)

	child, ok := f.state(t).SubagentOf("child")
	require.True(t, ok)
	assert.Equal(t, "found it", child.Result)
	assert.Zero(t, f.unclaimedCount(t))
}

func TestHeldScope_ARunnersExitDeadLettersItsHeldFrames(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, childTool("c1"))

	f.ingest.Retire(t.Context(), testChat, testRunner)

	assert.Equal(t, 1, f.unclaimedCount(t))
}

func TestHeldScope_ADrainedFrameThatCannotBeRecordedIsDeadLetteredWithItsReason(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, canonical.Event{Kind: hook.Telemetry, SessionID: "child"})

	f.api(t, spawnOn(hook.ToolPost, "child"))

	assert.Equal(t, 0, f.unclaimedCount(t))
}

func TestHeldScope_AFullChatDeadLettersItsOldestHeldFrame(
	t *testing.T,
) {
	f := apiChild(t)
	for i := range 257 {
		f.api(t, childTool(fmt.Sprintf("c%d", i)))
	}

	assert.Equal(t, 1, f.unclaimedCount(t))
	f.api(t, spawnOn(hook.ToolPost, "child"))
	drained := childToolIDs(t, f)
	require.Len(t, drained, 256)
	assert.Equal(t, "c1", drained[0], "the oldest went first, the rest in arrival order")
}
