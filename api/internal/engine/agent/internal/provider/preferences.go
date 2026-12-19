package provider

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Preferences interface {
	port.Store[agent.ProviderPreference, string]
	port.StoreLister[agent.ProviderPreference, string]
}
