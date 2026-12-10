package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type stages struct {
	descriptors *descriptor.Registry
	levels      *lifecycle.PermissionLevels
	spawn       spawnStages
	discovery   discoveryStages
	provider    providerStages
	transcript  transcriptStages
	terminal    terminalStages
}

func newStages(
	ports Ports,
) *stages {
	registry := descriptor.New(ports.Home)
	spawn := newSpawnStages(ports)
	discovery := newDiscoveryStages(ports, spawn.probes)
	return &stages{
		descriptors: registry,
		levels:      lifecycle.NewPermissionLevels(domain.PermissionLevels()),
		spawn:       spawn,
		discovery:   discovery,
		provider:    newProviderStages(ports, registry, discovery.inventory),
		transcript:  newTranscriptStages(ports),
		terminal:    newTerminalStages(ports),
	}
}
