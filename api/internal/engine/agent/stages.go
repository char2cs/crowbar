package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	threadthread "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type stages struct {
	records      *store.Store
	following    followingRecords
	descriptors  *descriptor.Registry
	lookup       descriptorLookup
	agents       hookAgents
	levels       *lifecycle.PermissionLevels
	live         liveStages
	spawn        spawnStages
	discovery    discoveryStages
	provider     providerStages
	transcript   transcriptStages
	terminal     terminalStages
	promptBasics promptBasics
	thread       *threadthread.Thread
	capabilities capabilityStages
	feeds        feedStages
	ingest       ingestStages
	termwait     *termwait.Watcher
	runner       runnerStages
	stop         stopStages
	sessions     sessionStages
	spawnRunner  spawnLifecycle
	switching    switchStages
	native       *lifecycle.NativeView
	compact      compactStages
	moves        moveStages
	unviewed     *lifecycle.UnviewedEnd
	prompt       promptStages
	snapshot     *snapshot.Threads
}

func newStages(
	ctx context.Context,
	ports Ports,
	records *store.Store,
) (
	root *stages,
) {
	root = &stages{records: records}
	root.descriptors = descriptor.New(ports.Home)
	root.lookup = descriptorLookup{registry: root.descriptors}
	root.agents = hookAgents{descriptors: root.lookup}
	root.levels = lifecycle.NewPermissionLevels(domain.PermissionLevels())
	root.live = newLiveStages(snapshotTouch{root: root})
	tools := provider.NewToolSwitch(ports.ProviderPreferences)
	root.spawn = newSpawnStages(ports, root.lookup, tools)
	root.discovery = newDiscoveryStages(ports, root.spawn.probes, root.descriptors.ModelManifest())
	root.provider = newProviderStages(ports, root.descriptors, root.discovery.inventory, tools)
	root.transcript = newTranscriptStages(ports, root.live.locks)
	root.terminal = newTerminalStages(ports)
	root.following = followingRecords{records: records, defaults: root.provider.defaults}
	root.promptBasics = newPromptBasics(ports)
	root.thread = newThread(ports, root)
	root.capabilities = newCapabilityStages(root)
	presence := threadLookup{records: records}
	root.feeds = newFeedStages(ctx, ports, root, presence)
	root.ingest = newIngestStages(ports, root, presence)
	root.termwait = newTermwait(ports, root)
	root.runner = newRunnerStages(ports, root)
	root.stop = newStopStages(ports, root)
	root.sessions = newSessionStages(ports, root)
	root.spawnRunner = newSpawnLifecycle(ports, root)
	root.switching = newSwitchStages(ports, root)
	root.native = newNativeView(ports, root)
	root.compact = newCompactStages(ports, root)
	root.moves = newMoveStages(ports, root)
	root.unviewed = newUnviewedEnd(ports, root)
	root.prompt = newPromptStages(ports, root)
	root.snapshot = newSnapshot(ports, root)
	return root
}
