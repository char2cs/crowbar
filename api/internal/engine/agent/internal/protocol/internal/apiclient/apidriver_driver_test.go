package apiclient_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apihttp"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"

	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/stretchr/testify/require"
)

type apidriverSendFailureCase struct {
	name      string
	canonical string
	script    []apidriverScriptedCall
	want      string
}

func TestApidriverSend_MergesValuesRememberedFromEarlierCaptures(t *testing.T) {
	stdio, seen := scriptedApidriverServer(t, []apidriverScriptedCall{
		{method: "thread/start", result: `{"thread":{"id":"t-9"}}`},
		{method: "turn/start", result: `{"turn":{"id":"turn-1"}}`},
		{method: "turn/interrupt", result: `{}`},
	})
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)
	_, err := drv.Dispatch(t.Context(), apidriverPrompt, map[string]string{"session_id": "", "cwd": apidriverCwd, "text": "hi"})
	require.NoError(t, err)

	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))

	require.Contains(t, (*seen)[2], `"threadId":"t-9"`)
	require.Contains(t, (*seen)[2], `"turnId":"turn-1"`)
}

func assertApidriverSendFailure(
	t *testing.T,
	tc apidriverSendFailureCase,
) {
	t.Helper()
	stdio, _ := scriptedApidriverServer(t, tc.script)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	err := drv.Send(t.Context(), tc.canonical, nil)

	require.ErrorContains(t, err, tc.want)
}

func TestApidriverSend_Failures(t *testing.T) {
	tests := []apidriverSendFailureCase{
		{
			name:      "a JSON-RPC error from the reply is propagated",
			canonical: "interrupt",
			script:    []apidriverScriptedCall{{method: "turn/interrupt", errCode: -32600, errMessage: "missing field `turnId`"}},
			want:      "missing field",
		},
		{name: "an undeclared outbound event is refused", canonical: "no-such-event", want: "does not declare outbound event"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertApidriverSendFailure(t, tc) })
	}
}

func TestApidriverAskID_AnAskNamesItsReplyRequestAndIdentifier(t *testing.T) {
	srv := testutil.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)
	_, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	<-srv.StreamOpened()

	srv.Event("1", "approval", `{"approval_id":"a7"}`)

	ev := nextApidriverEvent(t, drv)
	require.Equal(t, "permission", ev.Canonical)
	require.JSONEq(t, `{"request":"answer","id":"a7"}`, string(ev.AskID))
}

func startHTTPApidriver(
	t *testing.T,
	srv *testutil.FakeHTTP,
) *apiclient.ApidriverDriver {
	t.Helper()
	srv.Route("POST", "/runs", 200, `{"id":"r1"}`)
	srv.Route("POST", "/runs/r1/say", 200, `{}`)
	srv.Route("POST", "/runs/r1/cancel", 200, `{}`)
	srv.Route("POST", "/runs/r1/answers/a7", 200, `{}`)
	srv.StreamAt("/runs/r1/events")
	client := httpclient.NewHTTPDriverClient(httpwire.HTTPDriverConfig{
		BaseURL: srv.URL, StreamPath: "/runs/{run_id}/events",
		Requests: map[string]httpwire.HTTPDriverRequest{
			"create": {Method: "POST", Path: "/runs", Capture: map[string]string{"run_id": "id"}},
			"say":    {Method: "POST", Path: "/runs/{run_id}/say", Body: map[string]any{"text": "{text}"}},
			"cancel": {Method: "POST", Path: "/runs/{run_id}/cancel"},
			"answer": {Method: "POST", Path: "/runs/{run_id}/answers/{ask_id}", Body: map[string]any{"decision": "{decision}"}},
		},
	})
	drv, err := apihttp.StartApidriverHTTP(t.Context(), httpApidriverDescriptor(), client, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = drv.Close() })
	return drv
}

func httpApidriverDescriptor() *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID:      "web",
		Runtime: descriptor.RuntimeSpec{API: descriptor.APISpec{Delivery: descriptor.APIDeliveryHTTP}},
		Events: map[string]descriptor.EventSpec{
			"prompt": {
				Fresh:  []descriptor.CallStep{{Call: "create", Capture: map[string]string{"session_id": "id"}}},
				Action: []descriptor.CallStep{{Call: "say", Send: map[string]any{"text": "{text}"}}},
			},
			"interrupt": {Out: descriptor.WireRef{"cancel"}},
			"turn_stop": {API: &descriptor.ChannelBlock{In: descriptor.WireRef{"done"}}},
			"permission": {
				ReplyRequest: "answer",
				API: &descriptor.ChannelBlock{
					Ask: descriptor.WireRef{"approval"}, Map: descriptor.FieldMap{"ask_id": descriptor.Paths("approval_id")},
				},
			},
		},
	}
}
