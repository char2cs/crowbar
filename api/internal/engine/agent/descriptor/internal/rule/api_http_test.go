package rule_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func withWebsocket(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = spec.APISpec{
		Protocol: "jsonrpc", Delivery: spec.APIDeliveryWebsocket, Format: spec.APIFormatJSONRPCText,
		Connect:    []string{"agent-cli", "ws-ticket", "--json"},
		ConnectMap: spec.ConnectMap{URL: "url", Protocols: "protocols"},
		Handshake:  spec.HandshakeSpec{Call: "hello"},
	}
	return d
}

func withHTTP(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = spec.APISpec{
		Delivery: spec.APIDeliveryHTTP, Format: spec.APIFormatSSE,
		Connect:    []string{"agent-cli", "endpoint"},
		ConnectMap: spec.ConnectMap{URL: "base", Credential: "token"},
		Auth:       spec.AuthSpec{BearerPath: "credential"},
		Requests: map[string]spec.RequestSpec{
			"create": {Method: "POST", Path: "/runs", Body: map[string]any{"input": "{prompt}"}, Capture: map[string]string{"run_id": "id"}},
			"stop":   {Method: "POST", Path: "/runs/{run_id}/stop"},
		},
		Stream: spec.StreamSpec{Path: "/runs/{run_id}/events"},
	}
	return d
}

func TestAPITransport_AcceptsWebsocketAndHTTP(t *testing.T) {
	require.NoError(t, rule.Apply(withWebsocket(valid())))
	require.NoError(t, rule.Apply(withHTTP(valid())))

	d := withWebsocket(valid())
	d.Runtime.API.Connect, d.Runtime.API.ConnectMap, d.Runtime.API.StaticURL = nil, spec.ConnectMap{}, "wss://host.example/rpc"
	require.NoError(t, rule.Apply(d))
}
