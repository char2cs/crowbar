package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type listenerCase struct {
	name     string
	listener scenario.Listener
	wantErr  error
}

func checkListener(
	t *testing.T,
	tc listenerCase,
) {
	t.Helper()
	err := tc.listener.Validate()
	require.ErrorIs(t, err, tc.wantErr)
	if tc.wantErr != nil {
		require.ErrorContains(t, err, "unix, tcp, tls")
	}
}

func TestListenerValidate(t *testing.T) {
	tests := []listenerCase{
		{name: "unix", listener: scenario.ListenerUnix},
		{name: "tcp", listener: scenario.ListenerTCP},
		{name: "tls", listener: scenario.ListenerTLS},
		{name: "unknown names the vocabulary", listener: "udp", wantErr: scenario.ErrUnknownListener},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkListener(t, tc)
		})
	}
}
