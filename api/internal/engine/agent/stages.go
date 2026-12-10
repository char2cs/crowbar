package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type stages struct {
	descriptors *descriptor.Registry
	levels      *lifecycle.PermissionLevels
	defaults    *provider.Level
	gate        *provider.Descriptors
	offers      *provider.Offers
	choices     *provider.Choices
	inventory   *discovery.Inventory
	discovery   *discovery.Discovery
	slash       *discovery.SlashProber
	attachments *attachment.Service
	injector    *mcpinject.Injector
	probes      *spawn.ProbeExecutor
	launcher    port.Launcher
	locks       *transcript.Locks
	writer      transcript.LockWriter
	payloads    *transcript.Payloads
	drafts      *transcript.RowDrafts
}

func newStages(
	ports Ports,
) *stages {
	registry := descriptor.New(ports.Home)
	probes := spawn.NewProbeExecutor(ports.BinPath, nil, probeCall)
	live := discovery.New(
		discovery.NewModelProber(probes, newPathSelector(), discovery.NewManifestHTTPFetcher(ports.HTTP)),
		discovery.NewManifestFetch(ports.ManifestFetch),
	)
	inventory := discovery.NewInventory(live)
	gate := provider.NewDescriptors(registry)
	offers := provider.NewOffers(registry, inventory, inventory, ports.BinPath)
	locks := transcript.NewLocks()
	return &stages{
		descriptors: registry,
		levels:      lifecycle.NewPermissionLevels(domain.PermissionLevels()),
		defaults:    provider.NewLevel(ports.PermissionDefaults),
		gate:        gate,
		offers:      offers,
		choices:     provider.NewChoices(ports.ProviderPreferences, offers, gate),
		inventory:   inventory,
		discovery:   live,
		slash:       discovery.NewSlashProber(probes, newPathSelector()),
		attachments: attachment.New(func(threadID string) string {
			return ports.Paths.AttachmentsDir(ports.Home, threadID)
		}),
		injector: mcpinject.New(
			ports.Servers,
			ports.MCPTools,
			hookListener{url: ports.HookURL, home: ports.Home},
			mcpinject.NewRelayBindings(),
		),
		probes:   probes,
		launcher: spawn.NewLauncher(),
		locks:    locks,
		writer:   transcript.NewLockWriter(ports.Ledger, locks),
		payloads: transcript.NewPayloads(ports.Blobs),
		drafts:   transcript.NewRowDrafts(),
	}
}
