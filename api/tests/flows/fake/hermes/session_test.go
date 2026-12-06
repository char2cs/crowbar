package hermesfake_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
)

type relayFarm struct {
	t       *testing.T
	mu      sync.Mutex
	spawned []hermesfake.Server
	peers   []*fakeRelay
	failing []string
}

func (f *relayFarm) spawn(
	_ context.Context,
	server hermesfake.Server,
) (
	hermesfake.Peer,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	relay := newFakeRelay([]string{"get_review_scope", "set_chat_title"}, f.failing)
	f.spawned = append(f.spawned, server)
	f.peers = append(f.peers, relay)
	return relay, nil
}

func (f *relayFarm) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.spawned)
}

func TestSessionStartsOneRelayPerServerFromTheBlockItWasCreatedWith(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hi\n")
	session := r.client.create("crw", "crw_git")

	for range 2 {
		_, err := r.gateway.ListTools(t.Context(), session, "crw_git")
		require.NoError(t, err)
	}

	require.Equal(t, 1, r.relays.count())
	spawned := r.relays.spawned[0]
	require.Equal(t, "crw_git", spawned.Name)
	require.Equal(t, "crowbar", spawned.Command)
	require.Equal(t, []string{"mcp", "--relay", "relay-1", "--server", "crw_git"}, spawned.Args)
	require.Equal(t, []hermesfake.EnvVar{{Name: "CROWBAR_HOME", Value: "/home"}}, spawned.Env)
}

func TestSessionRelayRefusals(t *testing.T) {
	tests := []struct {
		name    string
		session func(r *rig) string
		server  string
		wantErr error
	}{
		{name: "unknown server", session: func(r *rig) string { return r.client.create("crw") }, server: "crw_git", wantErr: hermesfake.ErrUnknownServer},
		{name: "unknown session", session: func(*rig) string { return "missing" }, server: "crw", wantErr: hermesfake.ErrUnknownSession},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, "steps:\n  - do: text\n    text: hi\n")

			_, err := r.gateway.ListTools(t.Context(), tc.session(r), tc.server)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestSessionRelaysCloseWithTheGateway(t *testing.T) {
	r := newRig(t, "steps:\n  - do: text\n    text: hi\n")
	session := r.client.create("crw")
	_, err := r.gateway.ListTools(t.Context(), session, "crw")
	require.NoError(t, err)

	require.NoError(t, r.gateway.Close())

	require.True(t, r.relays.peers[0].closedFlag.Load())
}
