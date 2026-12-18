package protocol_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func httpEndpointDescriptor(api descriptor.APISpec) *descriptor.Descriptor {
	api.Delivery = descriptor.APIDeliveryHTTP
	api.Requests = map[string]descriptor.RequestSpec{
		"create": {Method: "POST", Path: "/runs", Capture: map[string]string{"run_id": "id"}},
	}
	api.Stream = descriptor.StreamSpec{Path: "/runs/{run_id}/events"}
	return &descriptor.Descriptor{
		ID:      "web",
		Runtime: descriptor.RuntimeSpec{API: api},
		Events: map[string]descriptor.EventSpec{
			"prompt": {Fresh: []descriptor.CallStep{{Call: "create", Capture: map[string]string{"session_id": "id"}}}},
		},
	}
}

func websocketEndpointDescriptor(api descriptor.APISpec) *descriptor.Descriptor {
	api.Delivery = descriptor.APIDeliveryWebsocket
	return &descriptor.Descriptor{ID: "p", Runtime: descriptor.RuntimeSpec{API: api}}
}

func printing(out string) connectref.ConnectExec {
	return failing(nil, out)
}

func failing(
	err error,
	out string,
) connectref.ConnectExec {
	return func(
		context.Context,
		[]string,
		[]string,
	) (
		[]byte,
		error,
	) {
		return []byte(out), err
	}
}

func openRun(
	t *testing.T,
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
	srv *testutil.FakeHTTP,
) []testutil.RecordedRequest {
	t.Helper()
	conn, err := protocol.StartAPIEndpoint(t.Context(), d, ep, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	_, err = conn.EstablishSession(t.Context(), "prompt", nil)
	require.NoError(t, err)
	return srv.Requests()
}

func newRunServer(t *testing.T) *testutil.FakeHTTP {
	t.Helper()
	srv := testutil.NewFakeHTTP(t)
	srv.Route("POST", "/runs", 200, `{"id":"r1"}`)
	srv.StreamAt("/runs/r1/events")
	return srv
}

func TestStartAPIEndpoint_HTTPStaticURLSendsTheBearerFromTheEnv(t *testing.T) {
	srv := newRunServer(t)
	d := httpEndpointDescriptor(descriptor.APISpec{StaticURL: srv.URL, Auth: descriptor.AuthSpec{BearerEnv: "SVC_TOKEN"}})

	reqs := openRun(t, d, connectref.Endpoint{Env: []string{"SVC_TOKEN=old", "SVC_TOKEN=secret"}}, srv)

	require.NotEmpty(t, reqs)
	assert.True(t, reqs[0].HasAuth)
}

func TestStartAPIEndpoint_HTTPTakesURLAndTokenFromTheConnectCommand(t *testing.T) {
	srv := newRunServer(t)
	d := httpEndpointDescriptor(descriptor.APISpec{
		Connect:    []string{"dial"},
		ConnectMap: descriptor.ConnectMap{URL: "endpoint.url"},
		Auth:       descriptor.AuthSpec{BearerPath: "endpoint.token"},
	})
	ep := connectref.Endpoint{Argv: []string{"dial"}, Run: printing(`{"endpoint":{"url":"` + srv.URL + `","token":"t"}}`)}

	reqs := openRun(t, d, ep, srv)

	require.NotEmpty(t, reqs)
	assert.True(t, reqs[0].HasAuth)
}

func TestStartAPIEndpoint_Refusals(t *testing.T) {
	forbiddenHeader := func(name string) *descriptor.Descriptor {
		return websocketEndpointDescriptor(descriptor.APISpec{
			Connect:    []string{"dial"},
			ConnectMap: descriptor.ConnectMap{URL: "url", Headers: map[string]string{name: "h"}},
		})
	}
	cases := []struct {
		name string
		d    *descriptor.Descriptor
		ep   connectref.Endpoint
		want string
	}{
		{
			name: "http with an unset bearer env",
			d:    httpEndpointDescriptor(descriptor.APISpec{StaticURL: "http://127.0.0.1:1", Auth: descriptor.AuthSpec{BearerEnv: "SVC_TOKEN"}}),
			ep:   connectref.Endpoint{Env: []string{"OTHER=x"}},
			want: "auth.bearer_env SVC_TOKEN is not set",
		},
		{
			name: "http with an empty bearer env",
			d:    httpEndpointDescriptor(descriptor.APISpec{StaticURL: "http://127.0.0.1:1", Auth: descriptor.AuthSpec{BearerEnv: "SVC_TOKEN"}}),
			ep:   connectref.Endpoint{Env: []string{"SVC_TOKEN="}},
			want: "auth.bearer_env SVC_TOKEN is not set",
		},
		{
			name: "http connect url that is not http",
			d: httpEndpointDescriptor(descriptor.APISpec{
				Connect: []string{"dial"}, ConnectMap: descriptor.ConnectMap{URL: "url"},
			}),
			ep:   connectref.Endpoint{Argv: []string{"dial"}, Run: printing(`{"url":"ws://host/x"}`)},
			want: "http or https URL",
		},
		{
			name: "http with websocket only connect fields",
			d: httpEndpointDescriptor(descriptor.APISpec{
				StaticURL: "http://127.0.0.1:1", ConnectMap: descriptor.ConnectMap{Headers: map[string]string{"X-A": "a"}},
			}),
			want: "for websocket delivery",
		},
		{
			name: "a delivery it does not dial",
			d:    &descriptor.Descriptor{ID: "p", Runtime: descriptor.RuntimeSpec{API: descriptor.APISpec{Delivery: descriptor.APIDeliveryStdio}}},
			want: "is not dialed",
		},
		{name: "websocket Authorization header", d: forbiddenHeader("Authorization"), ep: forbiddenHeaderEndpoint(), want: "is not allowed"},
		{name: "websocket Host header", d: forbiddenHeader("Host"), ep: forbiddenHeaderEndpoint(), want: "is not allowed"},
		{name: "websocket Sec-WebSocket header", d: forbiddenHeader("Sec-WebSocket-Key"), ep: forbiddenHeaderEndpoint(), want: "is not allowed"},
		{name: "websocket origin header in any case", d: forbiddenHeader("origin"), ep: forbiddenHeaderEndpoint(), want: "is not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := protocol.StartAPIEndpoint(t.Context(), tc.d, tc.ep, nil)

			require.ErrorContains(t, err, tc.want)
		})
	}
}

func forbiddenHeaderEndpoint() connectref.Endpoint {
	return connectref.Endpoint{Argv: []string{"dial"}, Run: printing(`{"url":"ws://127.0.0.1:1","h":"v"}`)}
}

func TestStartAPIEndpoint_WebsocketSurfacesAFailingConnectCommand(t *testing.T) {
	d := websocketEndpointDescriptor(descriptor.APISpec{Connect: []string{"dial"}, ConnectMap: descriptor.ConnectMap{URL: "url"}})
	boom := errors.New("boom")
	ep := connectref.Endpoint{Argv: []string{"dial"}, Run: failing(boom, "")}

	_, err := protocol.StartAPIEndpoint(t.Context(), d, ep, nil)

	require.ErrorIs(t, err, boom)
}

func TestCallOnce_RefusesANonWebsocketDelivery(t *testing.T) {
	d := httpEndpointDescriptor(descriptor.APISpec{})

	_, err := protocol.CallOnce(t.Context(), d, connectref.Endpoint{}, "list", nil)

	require.ErrorContains(t, err, "cannot make a one-off call")
}

func TestCallOnce_DialsTheStaticURLHandshakesAndReturnsTheResult(t *testing.T) {
	ws := testutil.NewFakeWS(t)
	d := websocketEndpointDescriptor(descriptor.APISpec{
		StaticURL: ws.URL(ws.NewTicket()), Handshake: descriptor.HandshakeSpec{Call: "hello"},
	})
	go answerListCalls(ws)

	raw, err := protocol.CallOnce(t.Context(), d, connectref.Endpoint{}, "list", map[string]any{})

	require.NoError(t, err)
	assert.JSONEq(t, `{"n":2}`, string(raw))
}

func answerListCalls(ws *testutil.FakeWS) {
	for frame := range ws.Frames {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(frame, &req) != nil || len(req.ID) == 0 {
			continue
		}
		result := `{}`
		if req.Method == "list" {
			result = `{"n":2}`
		}
		if ws.Send([]byte(`{"id":`+string(req.ID)+`,"result":`+result+`}`)) != nil {
			return
		}
	}
}
