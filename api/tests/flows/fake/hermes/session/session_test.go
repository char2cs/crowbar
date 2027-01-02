package session_test

import (
	"testing"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/session"
)

func TestSessionStartsOneRelayPerServerFromTheBlockItWasCreatedWith(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: text\n    text: hi\n")
	running := r.Client.Create("crw", "crw_git")

	for range 2 {
		_, err := r.Gateway.ListTools(t.Context(), running, "crw_git")
		require.NoError(t, err)
	}

	require.Equal(t, 1, r.Relays.Count())
	spawned := r.Relays.Spawned[0]
	require.Equal(t, "crw_git", spawned.Name)
	require.Equal(t, "crowbar", spawned.Command)
	require.Equal(t, []string{"mcp", "--relay", "relay-1", "--server", "crw_git"}, spawned.Args)
	require.Equal(t, []peer.EnvVar{{Name: "RELAY_REGION", Value: "south"}}, spawned.Env)
}

func TestSessionRelayRefusals(t *testing.T) {
	tests := []struct {
		name    string
		session func(r *testkit.Rig) string
		server  string
		wantErr error
	}{
		{name: "unknown server", session: func(r *testkit.Rig) string { return r.Client.Create("crw") }, server: "crw_git", wantErr: session.ErrUnknownServer},
		{name: "unknown session", session: func(*testkit.Rig) string { return "missing" }, server: "crw", wantErr: hermesfake.ErrUnknownSession},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.NewRig(t, "steps:\n  - do: text\n    text: hi\n")

			_, err := r.Gateway.ListTools(t.Context(), tc.session(r), tc.server)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestSessionRelaysCloseWithTheGateway(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: text\n    text: hi\n")
	running := r.Client.Create("crw")
	_, err := r.Gateway.ListTools(t.Context(), running, "crw")
	require.NoError(t, err)

	require.NoError(t, r.Gateway.Close())

	require.True(t, r.Relays.Peers[0].Closed())
}

func TestRegression_TwoSessionsNeverShareAnAdmission(t *testing.T) {
	_, first, _ := session.NewSession("one", "", nil).Begin(func() {})
	_, second, _ := session.NewSession("two", "", nil).Begin(func() {})

	require.NotEqual(t, first, second)
}
