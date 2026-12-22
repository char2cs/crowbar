package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	modeltermwait "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"

	domainpermission "github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type stages struct {
	records      *store.Store
	following    followingRecords
	descriptors  *descriptor.Registry
	lookup       descriptorLookup
	agents       hookAgents
	levels       permission.Levels
	live         liveStages
	spawn        spawnStages
	discovery    discoveryStages
	provider     providerStages
	transcript   transcriptStages
	terminal     terminalStages
	promptBasics promptBasics
	thread       *thread.Thread
	capabilities capabilityStages
	feeds        feedStages
	ingest       ingestStages
	termwait     modeltermwait.Watcher
	runner       runnerStages
	stop         stopStages
	sessions     sessionStages
	spawnRunner  lifecycle.Spawn
	switching    switchStages
	native       native.View
	compact      compactStages
	moves        moveStages
	unviewed     unviewed.Unviewing
	prompt       promptStages
	snapshot     snapshotStages
}

func newStages(
	ctx context.Context,
	ports Ports,
	records *store.Store,
) (
	root *stages,
	err error,
) {
	root = &stages{records: records}
	root.descriptors = descriptor.New(ports.Home)
	root.lookup = descriptorLookup{registry: root.descriptors}
	root.agents = hookAgents{descriptors: root.lookup}
	root.levels = permission.NewLevels(domainpermission.PermissionLevels())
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
	root.spawnRunner, err = newSpawnLifecycle(ports, root)
	if err != nil {
		return nil, fmt.Errorf("agent: spawn lifecycle: %w", err)
	}
	root.switching = newSwitchStages(ports, root)
	root.native = newNativeView(ports, root)
	root.compact = newCompactStages(ports, root)
	root.moves = newMoveStages(ports, root)
	root.unviewed = newUnviewedEnd(ports, root)
	root.prompt = newPromptStages(ports, root)
	root.snapshot = newSnapshot(ports, root)
	return root, nil
}
