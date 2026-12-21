package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type capabilityStages struct {
	provider  resume.Provider
	context   capability.CapabilitiesContext
	telemetry capability.CapabilitiesTelemetry
}

func newCapabilityStages(
	root *stages,
) capabilityStages {
	provider := resume.NewProvider(root.records)
	context := capability.NewCapabilitiesContext(root.records, provider.LastActive, root.lookup)
	return capabilityStages{
		provider:  provider,
		context:   context,
		telemetry: capability.NewCapabilitiesTelemetry(context, mapping.SurfaceTelemetry(mapping.TelemetryOnSurface)),
	}
}
