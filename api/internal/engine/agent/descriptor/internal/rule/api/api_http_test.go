package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func withWebsocket(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{
		Protocol: "jsonrpc", Delivery: api.DeliveryWebsocket, Format: api.FormatJSONRPCText,
		Connect:    []string{"agent-cli", "ws-ticket", "--json"},
		ConnectMap: wire.ConnectMap{URL: "url", Protocols: "protocols"},
		Handshake:  session.HandshakeSpec{Call: "hello"},
	}
	return d
}

func withHTTP(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{
		Delivery: api.DeliveryHTTP, Format: api.FormatSSE,
		Connect:    []string{"agent-cli", "endpoint"},
		ConnectMap: wire.ConnectMap{URL: "base", Credential: "token"},
		Auth:       api.AuthSpec{BearerPath: "credential"},
		Requests: map[string]api.RequestSpec{
			"create": {Method: "POST", Path: "/runs", Body: map[string]any{"input": "{prompt}"}, Capture: map[string]string{"run_id": "id"}},
			"stop":   {Method: "POST", Path: "/runs/{run_id}/stop"},
		},
		Stream: api.StreamSpec{Path: "/runs/{run_id}/events"},
	}
	return d
}

func TestAPITransport_AcceptsWebsocketAndHTTP(t *testing.T) {
	require.NoError(t, rule.Apply(withWebsocket(valid())))
	require.NoError(t, rule.Apply(withHTTP(valid())))

	d := withWebsocket(valid())
	d.Runtime.API.Connect, d.Runtime.API.ConnectMap, d.Runtime.API.StaticURL = nil, wire.ConnectMap{}, "wss://host.example/rpc"
	require.NoError(t, rule.Apply(d))
}
