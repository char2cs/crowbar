package enabling

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

type Preferences interface {
	record.Store[agent.ProviderPreference, string]
	record.Lister[agent.ProviderPreference, string]
}
