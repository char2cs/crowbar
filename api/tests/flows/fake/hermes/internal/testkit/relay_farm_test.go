package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestRelayFarmSpawnsOneRelayPerServer(t *testing.T) {
	tests := []struct {
		name      string
		servers   []string
		wantCount int
	}{
		{name: "no relay before use", servers: []string{"crw"}, wantCount: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := testkit.NewRig(t, testkit.BasicScript)
			rig.Client.Create(tc.servers...)
			require.Equal(t, tc.wantCount, rig.Relays.Count())
		})
	}
}

func TestRelayFarmSpawnRecordsTheServer(t *testing.T) {
	rig := testkit.NewRig(t, testkit.BasicScript)
	session := rig.Client.Create("crw")
	names, err := rig.Gateway.ListTools(t.Context(), session, "crw")
	require.NoError(t, err)
	require.Equal(t, []string{"get_review_scope", "set_chat_title"}, names)
	require.Equal(t, 1, rig.Relays.Count())
	require.Equal(t, "crw", rig.Relays.Spawned[0].Name)
	require.Len(t, rig.Relays.Peers, 1)
}
