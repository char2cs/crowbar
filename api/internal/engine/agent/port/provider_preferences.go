package port

import "github.com/char2cs/crowbar/api/internal/domain"

type ProviderPreferences interface {
	Store[domain.AgentProviderPreference, string]
	StoreLister[domain.AgentProviderPreference, string]
}
