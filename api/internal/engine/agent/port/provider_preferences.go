package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type ProviderPreferences interface {
	Store[agent.ProviderPreference, string]
	StoreLister[agent.ProviderPreference, string]
}
