package provider

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Preferences interface {
	port.Store[domain.AgentProviderPreference, string]
	port.StoreLister[domain.AgentProviderPreference, string]
}
