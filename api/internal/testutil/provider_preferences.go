package testutil

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

func NewProviderPreferences(
	stored ...agent.ProviderPreference,
) *MemoryStore[agent.ProviderPreference] {
	store := NewMemoryStore(func(p agent.ProviderPreference) string { return p.ProviderID })
	for _, pref := range stored {
		store.Rows[pref.ProviderID] = pref
	}
	return store
}
