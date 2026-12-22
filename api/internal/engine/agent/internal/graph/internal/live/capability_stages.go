package live

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type CapabilityStages struct {
	Provider  resume.Provider
	Context   capability.Lookup
	Telemetry capability.Telemetry
}

func NewCapabilityStages(
	records supplier.Records,
	descriptors supplier.Descriptors,
) CapabilityStages {
	provider := resume.NewProvider(records)
	context := capability.NewLookup(records, provider.LastActive, descriptors)
	return CapabilityStages{
		Provider:  provider,
		Context:   context,
		Telemetry: capability.NewTelemetry(context, mapping.SurfaceTelemetry(mapping.TelemetryOnSurface).TelemetryOnSurface),
	}
}
