package apiclient_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

const stepsDescriptorYAML = `
id: neutral
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello, notify: ready }
spawn:
  cmd: x
  interactive_required: true
events:
  prompt:
    fresh:
      - call: open
        send: { note: "{context}" }
        capture: { session_id: id }
    action:
      - call: submit
        send: { session: "{session_id}", text: "{text}" }
        capture: { fence: generation, live: active }
  interrupt:
    out: cancel
    send: { session: "{session_id}", fence: "{fence}", live: "{live}", tag: "g{fence}", retries: 2 }
`

type apidriverOptionalCase struct {
	name   string
	values map[string]string
	want   string
}

func TestApidriverSteps_ACapturedNumberKeepsItsJSONType(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "open", result: `{"id":"12345"}`},
		{method: "submit", result: `{"generation":7,"active":true}`},
		{method: "cancel", result: `{}`},
	})
	drv := startApidriver(t, parseApidriverDescriptor(t, stepsDescriptorYAML), stdio, nil)
	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "hi"})
	require.NoError(t, err)

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.JSONEq(t, `{"session":"12345","fence":7,"live":true,"tag":"g7","retries":2}`, (*seen)[2])
}

func TestApidriverSteps_ACaptureAbsentFromAResponseKeepsTheEarlierValue(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "open", result: `{"id":"12345"}`},
		{method: "submit", result: `{"generation":7,"active":true}`},
		{method: "submit", result: `{}`},
		{method: "cancel", result: `{}`},
	})
	drv := startApidriver(t, parseApidriverDescriptor(t, stepsDescriptorYAML), stdio, nil)
	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "one"})
	require.NoError(t, err)
	_, err = drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"text": "two"})
	require.NoError(t, err)

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.JSONEq(t, `{"session":"12345","fence":7,"live":true,"tag":"g7","retries":2}`, (*seen)[3])
}

func assertApidriverOptionalKey(
	t *testing.T,
	tc apidriverOptionalCase,
) {
	t.Helper()
	d := loadApidriverCodex(t)
	fresh := &d.Events["prompt"].Fresh[0]
	fresh.Send["pick"] = "{model.name}"
	fresh.Optional = []string{"pick"}
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{{method: "thread/start", result: apidriverThreadStart}})
	drv := startApidriver(t, d, stdio, nil)

	_, err := drv.EstablishSession(t.Context(), apidriverPrompt, tc.values)

	require.NoError(t, err)
	if tc.want == "" {
		require.NotContains(t, (*seen)[0], `"pick"`)
		return
	}
	require.Contains(t, (*seen)[0], tc.want)
}

func TestApidriverSteps_AnOptionalSendKeyIsOmittedWhileEmpty(t *testing.T) {
	tests := []apidriverOptionalCase{
		{name: "empty", values: map[string]string{"cwd": "/work"}},
		{name: "present", values: map[string]string{"cwd": "/work", "model.name": "m1"}, want: `"pick":"m1"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverOptionalKey(t, tc) })
	}
}

const rememberDescriptorYAML = `
id: neutral
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello, notify: ready }
    remember:
      - { in: progress, capture: { fence: generation, label: name } }
spawn:
  cmd: x
  interactive_required: true
events:
  warning:
    api:
      in: progress
      map: { message: name }
  interrupt:
    out: cancel
    send: { fence: "{captured.fence}", label: "{captured.label}", tag: "g{captured.fence}" }
`

func capturedApidriverStep(
	t *testing.T,
	raw []byte,
) (
	step string,
	ok bool,
) {
	t.Helper()
	var params struct {
		Captured map[string]string `json:"captured"`
	}
	require.NoError(t, json.Unmarshal(raw, &params))
	step, ok = params.Captured["step"]
	return step, ok
}

func writeApidriverStepFrames(linePeer *peer.LinePeer) {
	frames := []map[string]any{
		{"method": "step/begin", "params": map[string]any{"kind": "step", "iteration": 1}},
		{"method": "step/begin", "params": map[string]any{"kind": "other", "iteration": 9}},
		{"method": "step/begin", "params": map[string]any{"kind": "step", "iteration": 2}},
		{"method": "step/begin", "params": map[string]any{"kind": "step", "iteration": nil}},
	}
	for _, frame := range frames {
		if linePeer.WriteJSON(frame) != nil || linePeer.Write([]byte(itemStartedFx)) != nil {
			return
		}
	}
	_, _ = linePeer.Read()
}

func TestApidriverRemember_FrameValuesRideTheFramesAfterThem(t *testing.T) {
	stdio := fakeApidriverServer(t, writeApidriverStepFrames)
	d := loadApidriverCodex(t)
	d.Runtime.API.Remember = []descriptor.FrameCapture{{
		In: descriptor.WireRef{"step/begin"}, When: descriptor.WhenMap{"kind": {"step"}}, Capture: map[string]string{"step": "iteration"},
	}}
	drv := startApidriver(t, d, stdio, nil)

	var got []string
	for range 4 {
		ev := nextApidriverEvent(t, drv)
		require.Equal(t, "user_prompt", ev.Canonical)
		step, _ := capturedApidriverStep(t, ev.Raw)
		got = append(got, step)
	}

	assert.Equal(t, []string{"1", "1", "2", "2"}, got,
		"a frame its when: excludes captures nothing, and a null value keeps the last one")
}

func TestApidriverRemember_NothingRememberedAddsNothingToAFrame(t *testing.T) {
	stdio := fakeApidriverServer(t, func(linePeer *peer.LinePeer) { writeApidriverFrames(linePeer, []string{turnCompletedFx}) })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	ev := nextApidriverEvent(t, drv)

	_, ok := capturedApidriverStep(t, ev.Raw)
	assert.False(t, ok)
}

func serveApidriverProgress(
	linePeer *peer.LinePeer,
	cancelParams chan<- string,
) {
	for generation := 1; generation <= 3; generation++ {
		progress := map[string]any{"method": "progress", "params": map[string]any{"generation": generation, "name": "step"}}
		if linePeer.WriteJSON(progress) != nil {
			return
		}
	}
	var req apidriverRequest
	if linePeer.ReadJSON(&req) != nil {
		return
	}
	cancelParams <- string(req.Params)
	if linePeer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]any{}}) != nil {
		return
	}
	_, _ = linePeer.Read()
}

func TestApidriverRemember_SendExpandsTheLatestFrameNumberAsANumber(t *testing.T) {
	cancelParams := make(chan string, 1)
	stdio := fakeApidriverServer(t, func(linePeer *peer.LinePeer) { serveApidriverProgress(linePeer, cancelParams) })
	drv := startApidriver(t, parseApidriverDescriptor(t, rememberDescriptorYAML), stdio, nil)
	for range 3 {
		nextApidriverEvent(t, drv)
	}

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.JSONEq(t, `{"fence":3,"label":"step","tag":"g3"}`, <-cancelParams)
}

const serversDescriptorYAML = `
id: neutral
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    delivery: stdio
    format: ndjson
    serve: [x]
    handshake: { call: hello, notify: ready }
spawn:
  cmd: x
  interactive_required: true
events:
  prompt:
    fresh:
      - call: open
        send: { servers: "{mcp_servers}", note: "{context}" }
        capture: { session_id: id }
    resume:
      - call: reopen
        send: { servers: "{mcp_servers}", note: "{context}" }
    action:
      - call: submit
        send: { text: "{text}" }
`

func TestRegression_TheToolServersAreSentAsAJSONListOnEverySessionCall(t *testing.T) {
	tests := []struct {
		name   string
		call   string
		values map[string]string
	}{
		{name: "a new session", call: "open", values: map[string]string{"mcp_servers": `[{"name":"crw"}]`}},
		{name: "a resumed session", call: "reopen", values: map[string]string{"session_id": "s", "mcp_servers": `[{"name":"crw"}]`}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{{method: tc.call, result: `{"id":"s"}`}})
			drv := startApidriver(t, parseApidriverDescriptor(t, serversDescriptorYAML), stdio, nil)

			_, err := drv.EstablishSession(t.Context(), apidriverPrompt, tc.values)

			require.NoError(t, err)
			require.JSONEq(t, `{"servers":[{"name":"crw"}],"note":""}`, (*seen)[0])
		})
	}
}
