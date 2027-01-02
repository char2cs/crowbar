package graph

import (
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/substrate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/finish"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay/wake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func linkSubstrate(
	ports port.Set,
	built *Built,
) {
	built.Descriptors = descriptor.New(ports.Home)
	built.Lookup = lookup.NewDescriptors(built.Descriptors)
	built.Agents = substrate.NewHookAgents(built.Lookup)
	built.Levels = permission.NewLevels(setting.PermissionLevels())
	built.Live = live.NewLive(relay.NewSnapshotTouch(&built.Changes))
	tools := provider.NewToolSwitch(ports.ProviderPreferences)
	built.Spawn = probe.NewSpawnStages(
		ports.BinPath, ports.Servers, ports.HookURL, ports.Home, ports.Paths, built.Lookup, tools,
	)
	built.Discovery = substrate.NewDiscoveryStages(ports.ManifestFetch, ports.HTTP, ports.Home, built.Spawn.Probes, built.Descriptors.ModelManifest())
	built.Provider = substrate.NewProviderStages(
		ports.PermissionDefaults, ports.ProviderPreferences, ports.BinPath, built.Descriptors, built.Discovery.Inventory, tools,
	)
	built.Transcript = substrate.NewTranscriptStages(ports.Ledger, ports.LedgerReader, ports.Blobs, built.Live.Locks)
	built.Terminal = live.NewTerminalStages(ports.TerminalScreen)
	built.Handed = finish.New(ports.Ledger, built.Live.Table.ByThread, built.Lookup, built.Terminal.Screens)
	built.Following = record.NewFollowingRecords(built.Records, built.Provider.Defaults)
	built.Thread = record.NewThreadStage(
		built.Records, built.Live.Running, ports.Placement, ports.PlacementOwner, ports.Ledger, ports.FooterDeclarer,
		ports.PlacementFolders, built.Provider.Defaults, built.Descriptors, built.Levels, built.Provider.Choices,
		relay.NewPrompts(&built.Deliver), ports.PlacementTree, record.NewThreadStopper(&built.Stopper), ports.Operations,
		built.Live.Table, built.Live.Parks, wake.NewQueueWake(&built.Queued), ports.Now,
	)
	built.Capabilities = live.NewCapabilityStages(built.Records, built.Lookup)
}
