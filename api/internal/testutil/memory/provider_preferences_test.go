package memory

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

func TestNewProviderPreferences(t *testing.T) {
	tests := []struct {
		name   string
		stored []agent.ProviderPreference
		keys   []string
	}{
		{name: "no preferences", keys: nil},
		{name: "stored preferences are keyed by provider id", stored: []agent.ProviderPreference{{ProviderID: "p1"}, {ProviderID: "p2"}}, keys: []string{"p1", "p2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewProviderPreferences(tt.stored...)

			all, err := store.FindAll(t.Context())

			require.NoError(t, err)
			require.ElementsMatch(t, tt.keys, providerIDs(all))
		})
	}
}

func providerIDs(
	all []agent.ProviderPreference,
) (
	ids []string,
) {
	for _, pref := range all {
		ids = append(ids, pref.ProviderID)
	}
	return ids
}
