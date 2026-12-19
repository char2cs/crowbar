package testutil

import "github.com/char2cs/crowbar/api/internal/domain"

func NewProviderPreferences(
	stored ...domain.AgentProviderPreference,
) *MemoryStore[domain.AgentProviderPreference] {
	store := NewMemoryStore(func(p domain.AgentProviderPreference) string { return p.ProviderID })
	for _, pref := range stored {
		store.Rows[pref.ProviderID] = pref
	}
	return store
}
