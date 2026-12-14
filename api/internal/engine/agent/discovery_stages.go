package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type discoveryStages struct {
	live      *discovery.Discovery
	manifest  *discovery.ManifestFetch
	inventory *discovery.Inventory
	slash     *discovery.SlashProber
}

func newDiscoveryStages(
	ports Ports,
	probes *spawn.ProbeExecutor,
	manifestDoc []byte,
) discoveryStages {
	paths := discovery.ModelPaths{Select: mapping.Select, Field: mapping.Field}
	manifest := discovery.NewManifestFetch(ports.ManifestFetch)
	live := discovery.New(
		discovery.NewModelProber(probes, paths, discovery.NewManifestHTTPFetcher(ports.HTTP)),
		manifest,
	)
	return discoveryStages{
		live:      live,
		manifest:  manifest,
		inventory: discovery.NewInventory(live, ports.Home, manifestDoc),
		slash:     discovery.NewSlashProber(probes, paths),
	}
}
