package substrate

import (
	"net/http"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

type DiscoveryStages struct {
	Live      discovery.Discovery
	Manifest  discovery.ManifestFetch
	Inventory discovery.Inventory
	Slash     discovery.SlashProber
}

func NewDiscoveryStages(
	fetched record.Store[agent.ModelManifestFetch, string],
	client *http.Client,
	home string,
	probes spawn.ProbeExecutor,
	manifestDoc []byte,
) DiscoveryStages {
	paths := discovery.ModelPaths{Select: mapping.Select, Field: mapping.Field}
	manifest := discovery.NewManifestFetch(fetched)
	live := discovery.New(
		discovery.NewModelProber(probes, paths, discovery.NewManifestHTTPFetcher(client)),
		manifest,
	)
	return DiscoveryStages{
		Live:      live,
		Manifest:  manifest,
		Inventory: discovery.NewInventory(live, home, manifestDoc),
		Slash:     discovery.NewSlashProber(probes, paths),
	}
}
