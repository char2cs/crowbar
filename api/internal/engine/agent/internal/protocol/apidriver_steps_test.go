package protocol_test

import (
	"testing"

	"github.com/stretchr/testify/require"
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
