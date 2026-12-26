package apiclient_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

type apidriverFramesCase struct {
	name   string
	frames []string
}

type apidriverAskCase struct {
	wire string
	tool string
}

func writeApidriverFrames(
	linePeer *peer.LinePeer,
	frames []string,
) {
	for _, frame := range frames {
		if linePeer.Write([]byte(frame)) != nil {
			return
		}
	}
	_, _ = linePeer.Read()
}

func assertApidriverDelivers(
	t *testing.T,
	tc apidriverFramesCase,
) {
	t.Helper()
	stdio := fakeApidriverServer(t, func(linePeer *peer.LinePeer) { writeApidriverFrames(linePeer, tc.frames) })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	ev := nextApidriverEvent(t, drv)

	require.Equal(t, "turn_stop", ev.Canonical)
	require.Nil(t, ev.AskID)
	require.Contains(t, string(ev.Raw), "threadId")
}

func TestApidriverTranslate_DeliversCanonicalEventsAndSkipsMalformedFrames(t *testing.T) {
	tests := []apidriverFramesCase{
		{name: "a valid frame", frames: []string{turnCompletedFx}},
		{
			name:   "a malformed frame before a valid one",
			frames: []string{`{"method":"turn/completed","params":"not-an-object"}`, turnCompletedFx},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverDelivers(t, tc) })
	}
}

func serveApidriverAsk(
	linePeer *peer.LinePeer,
	wire string,
	replies chan<- []byte,
) {
	ask := map[string]any{"id": 7, "method": wire, "params": map[string]string{"reason": "why"}}
	if linePeer.WriteJSON(ask) != nil {
		return
	}
	msg, _ := linePeer.Read()
	replies <- msg
}

func assertApidriverAsk(
	t *testing.T,
	tc apidriverAskCase,
) {
	t.Helper()
	replies := make(chan []byte, 1)
	stdio := fakeApidriverServer(t, func(linePeer *peer.LinePeer) { serveApidriverAsk(linePeer, tc.wire, replies) })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	ev := nextApidriverEvent(t, drv)
	require.Equal(t, "permission", ev.Canonical)
	require.NotNil(t, ev.AskID)
	var params map[string]any
	require.NoError(t, json.Unmarshal(ev.Raw, &params))
	assert.Equal(t, tc.tool, params["tool"], "the tool identity comes from the matched wire method")
	require.NoError(t, drv.Reply(ev.AskID, []byte(`{"decision":"accept"}`)))

	var reply map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(<-replies, &reply))
	require.Equal(t, "7", string(reply["id"]))
	require.JSONEq(t, `{"decision":"accept"}`, string(reply["result"]))
}

func TestApidriverTranslate_AsksCarryAReplyChannelAndNameTheToolByWire(t *testing.T) {
	tests := []apidriverAskCase{
		{wire: "item/commandExecution/requestApproval", tool: "commandExecution"},
		{wire: "item/fileChange/requestApproval", tool: "fileChange"},
	}
	for _, tc := range tests {
		t.Run(tc.wire, func(t *testing.T) { assertApidriverAsk(t, tc) })
	}
}

type apidriverLostCase struct {
	name       string
	script     []apidriverScriptedCall
	wantLost   bool
	wantErr    string
	wantSeen   int
	wantOrigin []string
}

func TestApidriverDispatch_SendsTheStructuredActionPayloadAfterEstablishing(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "thread/start", result: `{"thread":{"id":"t-9"}}`},
		{method: "turn/start", result: `{"turn":{"id":"turn-1","status":"inProgress"}}`},
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	out, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{
		"session_id": "", "cwd": apidriverCwd, "text": "hello there",
	})

	require.NoError(t, err)
	require.Equal(t, "t-9", out["session_id"])
	require.JSONEq(t, `{"threadId":"t-9","input":[{"type":"text","text":"hello there"}]}`, (*seen)[1])
}

func TestApidriverDispatch_AnEstablishedConnectionKeepsTheThreadItOpened(t *testing.T) {
	for _, sessionID := range []string{"t-old", "t-new"} {
		t.Run("caller names "+sessionID, func(t *testing.T) {
			stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
				{method: "thread/start", result: `{"thread":{"id":"t-new"}}`},
				{method: "turn/start", result: `{"turn":{"id":"turn-1"}}`},
				{method: "turn/start", result: `{"turn":{"id":"turn-2"}}`},
			})
			drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
			_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd, "text": "first"})
			require.NoError(t, err)

			out, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": sessionID, "cwd": apidriverCwd, "text": "second"})

			require.NoError(t, err)
			require.Equal(t, "t-new", out["session_id"])
			require.Len(t, *seen, 3, "the second message does not re-run thread/start")
			require.Contains(t, (*seen)[2], `"threadId":"t-new"`)
		})
	}
}

func readApidriverRequest(
	t *testing.T,
	linePeer *peer.LinePeer,
) (req apidriverRequest) {
	t.Helper()
	assert.NoError(t, linePeer.ReadJSON(&req))
	return req
}

func respondApidriver(
	t *testing.T,
	linePeer *peer.LinePeer,
	id json.RawMessage,
	result string,
) {
	t.Helper()
	assert.NoError(t, linePeer.WriteJSON(map[string]any{"id": id, "result": json.RawMessage(result)}))
}

func serveApidriverRace(
	t *testing.T,
	linePeer *peer.LinePeer,
	secondStarted chan<- struct{},
	interruptParams chan<- string,
) {
	t.Helper()
	start := readApidriverRequest(t, linePeer)
	respondApidriver(t, linePeer, start.ID, `{"thread":{"id":"t-9"}}`)
	first := readApidriverRequest(t, linePeer)
	respondApidriver(t, linePeer, first.ID, `{"turn":{"id":"turn-1"}}`)
	second := readApidriverRequest(t, linePeer)
	close(secondStarted)
	interrupt := readApidriverRequest(t, linePeer)
	assert.Equal(t, "turn/interrupt", interrupt.Method)
	interruptParams <- string(interrupt.Params)
	respondApidriver(t, linePeer, interrupt.ID, `{}`)
	respondApidriver(t, linePeer, second.ID, `{"turn":{"id":"turn-2"}}`)
	_, _ = linePeer.Read()
}

func TestApidriverDispatch_AnInterruptRacingANewTurnStartNeverNamesThePreviousTurn(t *testing.T) {
	secondStarted := make(chan struct{})
	interruptParams := make(chan string, 1)
	stdio := fakeApidriverServer(t, func(linePeer *peer.LinePeer) {
		serveApidriverRace(t, linePeer, secondStarted, interruptParams)
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd, "text": "first"})
	require.NoError(t, err)
	secondDone := make(chan error, 1)
	go func() {
		_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "t-9", "cwd": apidriverCwd, "text": "second"})
		secondDone <- err
	}()
	<-secondStarted

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.NotContains(t, <-interruptParams, `"turnId":"turn-1"`)
	require.NoError(t, <-secondDone)
}

func assertApidriverLostSession(
	t *testing.T,
	tc apidriverLostCase,
) {
	t.Helper()
	stdio, seen := scriptedApidriverServer(t, tc.script)
	origins := &apidriverOrigins{}
	drv := startApidriver(t, loadApidriverCodex(t), stdio, origins.claim)
	establishApidriverAtSpawn(t, drv)

	out, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{
		"session_id": "t-1", "cwd": apidriverCwd, "text": "are you there?",
	})

	assert.Len(t, *seen, tc.wantSeen)
	assert.Equal(t, tc.wantOrigin, origins.ids)
	assert.Zero(t, origins.open, "every claim is closed")
	if tc.wantLost || tc.wantErr != "" {
		require.Error(t, err)
		assert.Equal(t, tc.wantLost, errors.Is(err, apiclient.ErrSessionLost))
		assert.Contains(t, err.Error(), tc.wantErr)
		return
	}
	require.NoError(t, err)
	require.Equal(t, "t-1", out["session_id"])
	require.Contains(t, (*seen)[2], `"threadId":"t-1"`)
	require.Contains(t, (*seen)[2], `"sandbox":"workspace-write"`, "recovery reuses the settings the connection was born with")
	require.Contains(t, (*seen)[3], `"are you there?"`)
}

func TestApidriverDispatch_ALostSession(t *testing.T) {
	tests := []apidriverLostCase{
		{
			name: "on turn start re-enters the same conversation and redelivers",
			script: []apidriverScriptedCall{
				{method: "thread/start", result: apidriverThreadStart},
				{method: "turn/start", errCode: apidriverLostCode, errMessage: apidriverLostOnTurn},
				{method: "thread/resume", result: apidriverThreadStart},
				{method: "turn/start", result: `{"turn":{"id":"turn-9"}}`},
			},
			wantSeen:   4,
			wantOrigin: []string{"t-1", "t-1"},
		},
		{
			name: "is lost once resume also refuses it",
			script: []apidriverScriptedCall{
				{method: "thread/start", result: apidriverThreadStart},
				{method: "turn/start", errCode: apidriverLostCode, errMessage: apidriverLostOnTurn},
				{method: "thread/resume", errCode: apidriverLostCode, errMessage: apidriverLostOnResume},
			},
			wantLost:   true,
			wantSeen:   3,
			wantOrigin: []string{"t-1"},
		},
		{
			name: "under an undeclared error code stays fatal",
			script: []apidriverScriptedCall{
				{method: "thread/start", result: apidriverThreadStart},
				{method: "turn/start", errCode: -32602, errMessage: "invalid params"},
			},
			wantErr:    "invalid params",
			wantSeen:   2,
			wantOrigin: []string{"t-1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverLostSession(t, tc) })
	}
}

func TestApidriverInjectAt_RunsTheDeclaredContextStepAfterResume(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "thread/resume", result: `{"thread":{"id":"sid-1"}}`},
		{method: "thread/inject_items", result: `{}`},
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, map[string]string{"session_id": "sid-1", "cwd": apidriverCwd})
	require.NoError(t, err)

	err = drv.InjectAt(t.Context(), "context", map[string]string{
		"session_id": "sid-1", "context": "while you were away, this happened",
	})

	require.NoError(t, err)
	require.Len(t, *seen, 2, "InjectAt reaches the wire as its own call, after resume")
	require.JSONEq(t, `{"threadId":"sid-1","items":[{"type":"message","role":"user","content":[{"type":"input_text","text":"while you were away, this happened"}]}]}`, (*seen)[1])
}

func TestApidriverInjectAt_AnUndeclaredMomentIsANoop(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	err := drv.InjectAt(t.Context(), "resume", map[string]string{"session_id": "sid-1"})

	require.NoError(t, err)
	require.Empty(t, *seen, "an undeclared moment never reaches the wire")
}

func loadCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func item(
	kind string,
	status string,
) map[string]any {
	fields := map[string]any{"type": kind, "id": "i1"}
	if status != "" {
		fields["status"] = status
	}
	return map[string]any{"item": fields}
}

func turn(status string) map[string]any {
	return map[string]any{"threadId": "t", "turn": map[string]any{"id": "tn", "status": status}}
}

func TestResolveDispatch_Codex(t *testing.T) {
	tests := []struct {
		name   string
		wire   string
		params map[string]any
		want   string
	}{
		{name: "a plain event", wire: "turn/completed", params: turn("completed"), want: "turn_stop"},
		{name: "an interrupted turn is still an ordinary stop", wire: "turn/completed", params: turn("interrupted"), want: "turn_stop"},
		{name: "a failed turn routes to turn_failed", wire: "turn/completed", params: turn("failed"), want: "turn_failed"},
		{name: "a sum type is told apart by its item type", wire: "item/started", params: item("userMessage", ""), want: "user_prompt"},
		{name: "a command item starts a tool", wire: "item/started", params: item("commandExecution", ""), want: "tool_pre"},
		{name: "a file change item starts a tool", wire: "item/started", params: item("fileChange", ""), want: "tool_pre"},
		{name: "an mcp item starts a tool", wire: "item/started", params: item("mcpToolCall", ""), want: "tool_pre"},
		{name: "a web search item starts a tool", wire: "item/started", params: item("webSearch", ""), want: "tool_pre"},
		{name: "a dynamic tool item starts a tool", wire: "item/started", params: item("dynamicToolCall", ""), want: "tool_pre"},
		{name: "a completed tool item closes via tool_post", wire: "item/completed", params: item("commandExecution", "completed"), want: "tool_post"},
		{name: "a statusless tool item still closes via tool_post", wire: "item/completed", params: item("webSearch", ""), want: "tool_post"},
		{name: "a failed tool item routes to tool_fail", wire: "item/completed", params: item("commandExecution", "failed"), want: "tool_fail"},
		{name: "a declined tool item routes to tool_fail", wire: "item/completed", params: item("commandExecution", "declined"), want: "tool_fail"},
		{name: "a command approval ask is a permission", wire: "item/commandExecution/requestApproval", params: map[string]any{"command": "ls"}, want: "permission"},
		{name: "a file change approval ask is a permission", wire: "item/fileChange/requestApproval", params: map[string]any{"reason": nil}, want: "permission"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			canonical, ok := apiclient.ResolveDispatch(loadCodex(t), tc.wire, tc.params)

			require.True(t, ok)
			assert.Equal(t, tc.want, canonical)
		})
	}
}

func TestResolveDispatch_Codex_Unresolved(t *testing.T) {
	tests := []struct {
		name   string
		wire   string
		params map[string]any
	}{
		{name: "a wire method nobody declared", wire: "some/method/nobody/declared", params: map[string]any{}},
		{name: "outbound events are never candidates", wire: "turn/start", params: map[string]any{}},
		{name: "the permissions approval is not the approval wire", wire: "item/permissions/requestApproval", params: map[string]any{}},
		{name: "a when clause that does not match falls through", wire: "item/started", params: item("reasoning", "")},
		{name: "idle thread status ends no turn", wire: "thread/status/changed", params: map[string]any{"status": map[string]any{"type": "idle"}}},
		{name: "system error thread status ends no turn", wire: "thread/status/changed", params: map[string]any{"status": map[string]any{"type": "systemError"}}},
		{name: "not loaded thread status ends no turn", wire: "thread/status/changed", params: map[string]any{"status": map[string]any{"type": "notLoaded"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, ok := apiclient.ResolveDispatch(loadCodex(t), tc.wire, tc.params)

			assert.False(t, ok)
		})
	}
}

func TestResolveDispatch_ChannelBlocks(t *testing.T) {
	d := &descriptor.Descriptor{
		Runtime: descriptor.RuntimeSpec{Transport: "api"},
		Events: map[string]descriptor.EventSpec{
			"tool_pre": {
				API: &descriptor.ChannelBlock{
					In:   descriptor.WireRef{"item/started"},
					When: descriptor.WhenMap{"item.type": {"commandExecution", "fileChange"}},
				},
				Hooks: &descriptor.ChannelBlock{In: descriptor.WireRef{"PreToolUse"}},
			},
			"permission": {
				API:   &descriptor.ChannelBlock{Ask: descriptor.WireRef{"approval/request"}},
				Hooks: &descriptor.ChannelBlock{Ask: descriptor.WireRef{"PermissionRequest"}},
			},
			"subagent_pre": {Transport: "hooks", In: descriptor.WireRef{"SubagentStart"}},
		},
	}
	tests := []struct {
		name   string
		wire   string
		params map[string]any
		want   string
	}{
		{name: "the api block's own in resolves", wire: "item/started", params: item("commandExecution", ""), want: "tool_pre"},
		{name: "the api block's own ask resolves", wire: "approval/request", params: map[string]any{}, want: "permission"},
		{name: "a hooks wire name does not resolve on the api transport", wire: "PreToolUse", params: map[string]any{}},
		{name: "a hooks ask name does not resolve on the api transport", wire: "PermissionRequest", params: map[string]any{}},
		{name: "the api block's when clause still gates the sum type", wire: "item/started", params: item("reasoning", "")},
		{name: "a flat hooks event is never an api candidate", wire: "SubagentStart", params: map[string]any{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			canonical, ok := apiclient.ResolveDispatch(d, tc.wire, tc.params)

			assert.Equal(t, tc.want != "", ok)
			assert.Equal(t, tc.want, canonical)
		})
	}
}

func TestDispatchRiders_AFrameDeclaredAlsoCarriesItsDiff(t *testing.T) {
	d := &descriptor.Descriptor{
		Runtime: descriptor.RuntimeSpec{Transport: "api"},
		Events: map[string]descriptor.EventSpec{
			"tool_post":   {In: descriptor.WireRef{"tool/done"}},
			"diff_update": {In: descriptor.WireRef{"tool/done"}, Also: true},
		},
	}
	params := map[string]any{"id": "t1", "diff": "--- a/f\n+++ b/f\n"}

	primary, ok := apiclient.ResolveDispatch(d, "tool/done", params)

	require.True(t, ok)
	assert.Equal(t, "tool_post", primary, "a rider is never the frame's own event")
	assert.Equal(t, []string{"diff_update"}, apiclient.DispatchRiders(d, "tool/done", params))
	assert.Empty(t, apiclient.DispatchRiders(d, "tool/other", params))
}

func TestResolveDispatch_ARiderAloneIsNotAPrimary(t *testing.T) {
	d := &descriptor.Descriptor{
		Runtime: descriptor.RuntimeSpec{Transport: "api"},
		Events: map[string]descriptor.EventSpec{
			"diff_update": {In: descriptor.WireRef{"tool/done"}, Also: true},
		},
	}

	_, ok := apiclient.ResolveDispatch(d, "tool/done", map[string]any{})

	assert.False(t, ok)
}
