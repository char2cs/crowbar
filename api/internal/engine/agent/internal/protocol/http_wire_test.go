package protocol_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func TestApidriverHTTPWire_ReplyAnswersAnAskThroughItsReplyRequest(t *testing.T) {
	srv := peer.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)
	_, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	<-srv.StreamOpened()
	srv.Event("1", "approval", `{"approval_id":"a7"}`)
	ev := nextApidriverEvent(t, drv)

	require.NoError(t, drv.Reply(ev.AskID, []byte(`{"decision":"allow"}`)))

	require.Contains(t, postedApidriverBodies(srv), `/runs/r1/answers/a7 {"decision":"allow"}`)
}

func TestApidriverHTTPWire_ReplyRefusesAMalformedAskID(t *testing.T) {
	srv := peer.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)

	err := drv.Reply([]byte(`not json`), []byte(`{}`))

	require.ErrorContains(t, err, "ask id")
}

func nextApidriverEvent(
	t *testing.T,
	drv protocol.Conn,
) protocol.ApidriverEvent {
	t.Helper()
	select {
	case ev, ok := <-drv.Events():
		require.True(t, ok, "events closed")
		return ev
	case <-time.After(apidriverWait):
		t.Fatal("timed out waiting for an event")
		return protocol.ApidriverEvent{}
	}
}

func httpApidriverDescriptor(staticURL string) *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID: "web",
		Runtime: descriptor.RuntimeSpec{API: descriptor.APISpec{
			Delivery:  descriptor.APIDeliveryHTTP,
			StaticURL: staticURL,
			Stream:    descriptor.StreamSpec{Path: "/runs/{run_id}/events"},
			Requests: map[string]descriptor.RequestSpec{
				"create": {Method: "POST", Path: "/runs", Capture: map[string]string{"run_id": "id"}},
				"say":    {Method: "POST", Path: "/runs/{run_id}/say", Body: map[string]any{"text": "{text}"}},
				"cancel": {Method: "POST", Path: "/runs/{run_id}/cancel"},
				"answer": {Method: "POST", Path: "/runs/{run_id}/answers/{ask_id}", Body: map[string]any{"decision": "{decision}"}},
			},
		}},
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
	srv *peer.FakeHTTP,
) protocol.Conn {
	t.Helper()
	srv.Route("POST", "/runs", 200, `{"id":"r1"}`)
	srv.Route("POST", "/runs/r1/say", 200, `{}`)
	srv.Route("POST", "/runs/r1/cancel", 200, `{}`)
	srv.Route("POST", "/runs/r1/answers/a7", 200, `{}`)
	srv.StreamAt("/runs/r1/events")
	drv, err := protocol.StartAPIEndpoint(t.Context(), httpApidriverDescriptor(srv.URL), connectref.Endpoint{}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = drv.Close() })
	return drv
}

func postedApidriverBodies(srv *peer.FakeHTTP) (bodies []string) {
	for _, request := range srv.Requests() {
		if request.Method == "POST" {
			bodies = append(bodies, request.Path+" "+request.Body)
		}
	}
	return bodies
}

func TestStartApidriverHTTP_RunsTheDeclaredStepsAndDeliversStreamEvents(t *testing.T) {
	srv := peer.NewFakeHTTP(t)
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

func TestApidriverAskID_AnAskNamesItsReplyRequestAndIdentifier(t *testing.T) {
	srv := peer.NewFakeHTTP(t)
	drv := startHTTPApidriver(t, srv)
	_, err := drv.Dispatch(t.Context(), "prompt", map[string]string{"text": "hi"})
	require.NoError(t, err)
	<-srv.StreamOpened()

	srv.Event("1", "approval", `{"approval_id":"a7"}`)

	ev := nextApidriverEvent(t, drv)
	require.Equal(t, "permission", ev.Canonical)
	require.JSONEq(t, `{"request":"answer","id":"a7"}`, string(ev.AskID))
}
