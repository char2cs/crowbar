package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/relocate"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/session"
	resumesession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/watch"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/stream"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/probe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/substrate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	snapshotstore "github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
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
	following    supplier.Records
	stopper      late.Late[halt.Thread]
	descriptors  descriptor.Registry
	lookup       supplier.Descriptors
	agents       port.HookAgents
	levels       permission.Levels
	live         liveStages
	spawn        probe.SpawnStages
	discovery    substrate.DiscoveryStages
	provider     substrate.ProviderStages
	transcript   substrate.TranscriptStages
	terminal     terminalStages
	promptBasics promptBasics
	thread       *thread.Thread
	capabilities capabilityStages
	feeds        stream.FeedStages
	watching     late.Late[intake.Watching]
	ingest       ingestStages
	termwait     modeltermwait.Watcher
	runner       runner.Runner
	stop         runner.StopStages
	sessions     resumesession.ResumeSessions
	spawnRunner  lifecycle.Spawn
	switching    runner.SwitchStages
	native       native.View
	compact      relocate.CompactStages
	moves        relocate.MoveStages
	unviewed     unviewed.Unviewing
	prompt       promptStages
	snapshot     watch.SnapshotStages
	changes      late.Late[snapshotstore.Changes]
	send         late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
	) (
		submission.Submission,
		error,
	)]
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
	root.lookup = lookup.NewDescriptors(root.descriptors)
	root.agents = substrate.NewHookAgents(root.lookup)
	root.levels = permission.NewLevels(domainpermission.Levels())
	root.live = newLiveStages(relay.NewSnapshotTouch(&root.changes))
	tools := provider.NewToolSwitch(ports.ProviderPreferences)
	root.spawn = probe.NewSpawnStages(
		ports.BinPath, ports.Servers, ports.HookURL, ports.Home, ports.Paths, root.lookup, tools,
	)
	root.discovery = substrate.NewDiscoveryStages(ports.ManifestFetch, ports.HTTP, ports.Home, root.spawn.Probes, root.descriptors.ModelManifest())
	root.provider = substrate.NewProviderStages(
		ports.PermissionDefaults, ports.ProviderPreferences, ports.BinPath, root.descriptors, root.discovery.Inventory, tools,
	)
	root.transcript = substrate.NewTranscriptStages(ports.Ledger, ports.LedgerReader, ports.Blobs, root.live.locks)
	root.terminal = newTerminalStages(ports)
	root.following = record.NewFollowingRecords(records, root.provider.Defaults)
	root.promptBasics = newPromptBasics(ports)
	root.thread = record.NewThreadStage(
		root.records, root.live.running, ports.Placement, ports.PlacementOwner, ports.Ledger, ports.FooterDeclarer,
		ports.PlacementFolders, root.provider.Defaults, root.descriptors, root.levels, root.provider.Choices,
		relay.NewPrompts(&root.send), ports.PlacementTree, record.NewThreadStopper(&root.stopper), ports.Operations,
		root.live.table, ports.Now,
	)
	root.capabilities = newCapabilityStages(root)
	presence := lookup.NewPresence(records.Get)
	root.feeds = stream.NewFeedStages(
		ctx, ports.ChatTelemetry, ports.Ledger, ports.LedgerReader, ports.LedgerWindow, ports.Blobs,
		ports.PlacementTree, ports.HandoffTexts, root.transcript.Turns, presence, &root.watching,
	)
	root.ingest = newIngestStages(ports, root, presence, lookup.NewDirs(records.Get))
	root.watching.Bind(root.ingest.watching)
	root.termwait = watch.NewTermwait(
		root.live.table, ports.Ledger, ports.TerminalScreen, root.lookup.Get, relay.NewWaitPublisher(&root.changes),
		root.live.locks, root.ingest.watching,
	)
	root.runner = runner.NewRunner(
		root.ingest.exiting, ports.Ledger, root.live.table, root.live.conns, root.live.attached, root.live.surfaces,
		root.live.locks, ports.Terminal, relay.NewInjectionRecords(root.promptBasics.injections),
		root.promptBasics.desk.ReleaseRunner, relay.NewSnapshotTouch(&root.changes),
	)
	root.stop = runner.NewStopStages(
		ports.Ledger, root.live.table, root.live.conns, root.lookup, ports.Terminal,
		root.terminal.bracketedPaste.BracketedPaste, root.ingest.watching.LiveDiff, root.runner.Ending,
		root.live.background, root.live.parks, root.live.locks, root.live.phases,
		relay.NewSnapshotTouch(&root.changes),
	)
	root.stopper.Bind(root.stop.Thread)
	root.sessions = session.NewResumeSessions(
		ports.Ledger, ports.LedgerOwners, root.live.table, root.live.background, root.runner.Ending, root.runner.Retirer,
		root.agents, relay.NewSnapshotTouch(&root.changes),
	)
	root.spawnRunner, err = newSpawnLifecycle(ports, root)
	if err != nil {
		return nil, fmt.Errorf("agent: spawn lifecycle: %w", err)
	}
	root.switching = runner.NewSwitchStages(
		ports.Ledger, ports.LedgerReader, root.live.table, root.live.holds, root.live.phases, root.stop.Stale.Settle,
		root.provider.Choices, root.lookup, root.feeds.Windowing, root.runner.Displacing,
		root.spawnRunner.Runner.Spawn, root.thread.SetSurface, root.capabilities.provider,
	)
	root.native = newNativeView(ports, root)
	root.compact = relocate.NewCompactStages(
		root.capabilities.context.Of, ports.Ledger, root.live.table, root.live.conns, relay.NewSubmit(&root.send),
	)
	root.moves = relocate.NewMoveStages(
		ports.Ledger, ports.LedgerSweep, root.records, ports.Emitter, ports.DB, root.live.holds, root.live.table,
		root.live.background, root.runner.Closing.Quit, root.thread, relay.NewSnapshotTouch(&root.changes),
		root.descriptors, lookup.NewOverrideCheck(root.descriptors), root.stop.Stale.Settle, root.runner.Dirs,
		ports.Paths, ports.Home,
	)
	root.unviewed = newUnviewedEnd(ports, root)
	root.prompt = newPromptStages(ports, root)
	root.send.Bind(root.prompt.prompt.Send)
	root.snapshot = watch.NewSnapshotStages(
		ports.Now().UnixMicro(), root.records, ports.LedgerReader, root.live.phases, root.termwait, root.live.table,
		root.live.attached, root.feeds.Publishing.Announce,
	)
	root.changes.Bind(root.snapshot.Changes)
	return root, nil
}
