package protocol_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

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

func writeApidriverStepFrames(peer *testutil.LinePeer) {
	frames := []map[string]any{
		{"method": "step/begin", "params": map[string]any{"kind": "step", "iteration": 1}},
		{"method": "step/begin", "params": map[string]any{"kind": "other", "iteration": 9}},
		{"method": "step/begin", "params": map[string]any{"kind": "step", "iteration": 2}},
		{"method": "step/begin", "params": map[string]any{"kind": "step", "iteration": nil}},
	}
	for _, frame := range frames {
		if peer.WriteJSON(frame) != nil || peer.Write([]byte(itemStartedFx)) != nil {
			return
		}
	}
	_, _ = peer.Read()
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
	stdio := fakeApidriverServer(t, func(peer *testutil.LinePeer) { writeApidriverFrames(peer, []string{turnCompletedFx}) })
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	ev := nextApidriverEvent(t, drv)

	_, ok := capturedApidriverStep(t, ev.Raw)
	assert.False(t, ok)
}

func serveApidriverProgress(
	peer *testutil.LinePeer,
	cancelParams chan<- string,
) {
	for generation := 1; generation <= 3; generation++ {
		progress := map[string]any{"method": "progress", "params": map[string]any{"generation": generation, "name": "step"}}
		if peer.WriteJSON(progress) != nil {
			return
		}
	}
	var req apidriverRequest
	if peer.ReadJSON(&req) != nil {
		return
	}
	cancelParams <- string(req.Params)
	if peer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]any{}}) != nil {
		return
	}
	_, _ = peer.Read()
}

func TestApidriverRemember_SendExpandsTheLatestFrameNumberAsANumber(t *testing.T) {
	cancelParams := make(chan string, 1)
	stdio := fakeApidriverServer(t, func(peer *testutil.LinePeer) { serveApidriverProgress(peer, cancelParams) })
	drv := startApidriver(t, parseApidriverDescriptor(t, rememberDescriptorYAML), stdio, nil)
	for range 3 {
		nextApidriverEvent(t, drv)
	}

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.JSONEq(t, `{"fence":3,"label":"step","tag":"g3"}`, <-cancelParams)
}
