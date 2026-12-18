package condition_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

type listenerCase struct {
	name     string
	listener condition.Listener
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
		{name: "unix", listener: condition.ListenerUnix},
		{name: "tcp", listener: condition.ListenerTCP},
		{name: "tls", listener: condition.ListenerTLS},
		{name: "unknown names the vocabulary", listener: "udp", wantErr: condition.ErrUnknownListener},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkListener(t, tc)
		})
	}
}
