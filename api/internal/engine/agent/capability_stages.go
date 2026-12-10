package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type capabilityStages struct {
	provider  *lifecycle.ResumeProvider
	context   *lifecycle.CapabilitiesContext
	telemetry *lifecycle.CapabilitiesTelemetry
}

func newCapabilityStages(
	root *stages,
) capabilityStages {
	provider := lifecycle.NewResumeProvider(root.records)
	context := lifecycle.NewCapabilitiesContext(root.records, provider, root.lookup)
	return capabilityStages{
		provider:  provider,
		context:   context,
		telemetry: lifecycle.NewCapabilitiesTelemetry(context, mapping.SurfaceTelemetry(mapping.TelemetryOnSurface)),
	}
}
