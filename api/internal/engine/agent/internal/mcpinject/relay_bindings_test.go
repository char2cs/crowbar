package mcpinject_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

var _ mcpinject.RelayServers = (*mcpinject.RelayBindings)(nil)

func bound(
	t *testing.T,
	names map[string][]string,
) *mcpinject.RelayBindings {
	t.Helper()
	bindings := mcpinject.NewRelayBindings()
	for relay, servers := range names {
		require.NoError(t, bindings.Bind(t.Context(), relay, servers))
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
	bindings := mcpinject.NewRelayBindings()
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
