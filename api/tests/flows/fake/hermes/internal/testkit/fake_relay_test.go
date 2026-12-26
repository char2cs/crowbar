package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestFakeRelayAnswers(t *testing.T) {
	tests := []struct {
		name     string
		failing  []string
		request  string
		wantLast string
	}{
		{name: "tools list", request: `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, wantLast: `{"jsonrpc":"2.0","id":1,"result":{"tools":[{"name":"a"}]}}`},
		{name: "refused method", failing: []string{testkit.MethodInitialize}, request: `{"jsonrpc":"2.0","id":2,"method":"initialize"}`, wantLast: `{"jsonrpc":"2.0","id":2,"error":{"code":-32000,"message":"relay refused"}}`},
		{name: "tool call", request: `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"a","arguments":{}}}`, wantLast: `{"jsonrpc":"2.0","id":3,"result":{"content":[{"text":"called a map[]","type":"text"}]}}`},
		{name: "other method", request: `{"jsonrpc":"2.0","id":4,"method":"ping"}`, wantLast: `{"jsonrpc":"2.0","id":4,"result":{}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			relay := testkit.NewFakeRelay([]string{"a"}, tc.failing)
			require.NoError(t, relay.Send([]byte(tc.request)))
			progress, err := relay.Receive(t.Context())
			require.NoError(t, err)
			require.Contains(t, string(progress), "notifications/progress")
			answer, err := relay.Receive(t.Context())
			require.NoError(t, err)
			require.JSONEq(t, tc.wantLast, string(answer))
		})
	}
}

func TestFakeRelayIgnoresNotificationsAndRefusesGarbage(t *testing.T) {
	relay := testkit.NewFakeRelay(nil, nil)
	require.NoError(t, relay.Send([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)))
	require.Error(t, relay.Send([]byte("not json")))
}

func TestFakeRelayClose(t *testing.T) {
	relay := testkit.NewFakeRelay(nil, nil)
	require.False(t, relay.Closed())
	require.NoError(t, relay.Close())
	require.True(t, relay.Closed())
}
