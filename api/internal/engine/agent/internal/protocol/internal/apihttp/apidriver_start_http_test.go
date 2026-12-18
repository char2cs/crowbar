package apihttp_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apihttp"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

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

func postedApidriverBodies(srv *testutil.FakeHTTP) (bodies []string) {
	for _, request := range srv.Requests() {
		if request.Method == "POST" {
			bodies = append(bodies, request.Path+" "+request.Body)
		}
	}
	return bodies
}

func TestStartApidriverHTTP_RunsTheDeclaredStepsAndDeliversStreamEvents(t *testing.T) {
	srv := testutil.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)

	out, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	require.Equal(t, "r1", out["session_id"])
	<-srv.StreamOpened()
	require.NoError(t, drv.Send(t.Context(), "interrupt", nil))
	srv.Event("1", "done", `{}`)

	require.Equal(t, "turn_stop", nextApidriverEvent(t, drv).Canonical)
	require.Equal(t, []string{"/runs ", `/runs/r1/say {"text":"hi"}`, "/runs/r1/cancel "}, postedApidriverBodies(srv))
}
