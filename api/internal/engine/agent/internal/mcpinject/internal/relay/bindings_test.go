package relay_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func bound(
	t *testing.T,
	names map[string][]string,
) relay.Servers {
	t.Helper()
	bindings := relay.NewBindings()
	for relayID, servers := range names {
		require.NoError(t, bindings.Bind(t.Context(), relayID, servers))
	}
	return bindings
}

func TestRelayBindings(t *testing.T) {
	tests := []struct {
		name  string
		bound map[string][]string
		relay string
		want  []string
	}{
		{name: "unbound relay", relay: "r1", want: nil},
		{name: "bound relay", bound: map[string][]string{"r1": {"crw", "crw_a"}}, relay: "r1", want: []string{"crw", "crw_a"}},
		{name: "other relay unaffected", bound: map[string][]string{"r2": {"crw"}}, relay: "r1", want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bindings := bound(t, tc.bound)

			got, err := bindings.Servers(t.Context(), tc.relay)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRelayBindings_KeepsACopy(t *testing.T) {
	bindings := relay.NewBindings()
	names := []string{"crw", "crw_a"}
	require.NoError(t, bindings.Bind(t.Context(), "r1", names))
	names[0] = "changed"

	got, err := bindings.Servers(t.Context(), "r1")
	require.NoError(t, err)
	got[1] = "changed"
	again, err := bindings.Servers(t.Context(), "r1")

	require.NoError(t, err)
	assert.Equal(t, []string{"crw", "crw_a"}, again)
}

func TestRelayBindings_AnUnboundRelayIsNotKept(t *testing.T) {
	bindings := bound(t, map[string][]string{"r1": {"crw"}})

	bindings.Unbind("r1")

	got, err := bindings.Servers(t.Context(), "r1")
	require.NoError(t, err)
	assert.Empty(t, got)
}
