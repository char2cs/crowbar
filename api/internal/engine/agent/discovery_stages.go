package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type discoveryStages struct {
	live      *discovery.Discovery
	inventory *discovery.Inventory
	slash     *discovery.SlashProber
}

func newDiscoveryStages(
	ports Ports,
	probes *spawn.ProbeExecutor,
) discoveryStages {
	paths := discovery.ModelPaths{Select: mapping.Select, Field: mapping.Field}
	live := discovery.New(
		discovery.NewModelProber(probes, paths, discovery.NewManifestHTTPFetcher(ports.HTTP)),
		discovery.NewManifestFetch(ports.ManifestFetch),
	)
	return discoveryStages{
		live:      live,
		inventory: discovery.NewInventory(live),
		slash:     discovery.NewSlashProber(probes, paths),
	}
}
