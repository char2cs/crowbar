package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

type ProviderPreferences interface {
	record.Store[agent.ProviderPreference, string]
	record.Lister[agent.ProviderPreference, string]
}
