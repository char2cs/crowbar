package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/deliver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/dispatch"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/ingest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph/live"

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
	live         live.Live
	spawn        probe.SpawnStages
	discovery    substrate.DiscoveryStages
	provider     substrate.ProviderStages
	transcript   substrate.TranscriptStages
	terminal     live.TerminalStages
	promptBasics promptBasics
	thread       *thread.Thread
	capabilities live.CapabilityStages
	feeds        stream.FeedStages
	watching     late.Late[intake.Watching]
	ingest       ingest.Ingest
	termwait     modeltermwait.Watcher
	runner       runner.Runner
	stop         runner.StopStages
	sessions     resumesession.ResumeSessions
	resuming     late.Late[resumesession.ResumeSessions]
	spawnRunner  lifecycle.Spawn
	switching    runner.SwitchStages
	native       native.View
	compact      relocate.CompactStages
	moves        relocate.MoveStages
	unviewed     unviewed.Unviewing
	prompt       dispatch.PromptStages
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
	root.live = live.NewLive(relay.NewSnapshotTouch(&root.changes))
	tools := provider.NewToolSwitch(ports.ProviderPreferences)
	root.spawn = probe.NewSpawnStages(
		ports.BinPath, ports.Servers, ports.HookURL, ports.Home, ports.Paths, root.lookup, tools,
	)
	root.discovery = substrate.NewDiscoveryStages(ports.ManifestFetch, ports.HTTP, ports.Home, root.spawn.Probes, root.descriptors.ModelManifest())
	root.provider = substrate.NewProviderStages(
		ports.PermissionDefaults, ports.ProviderPreferences, ports.BinPath, root.descriptors, root.discovery.Inventory, tools,
	)
	root.transcript = substrate.NewTranscriptStages(ports.Ledger, ports.LedgerReader, ports.Blobs, root.live.Locks)
	root.terminal = live.NewTerminalStages(ports.TerminalScreen)
	root.following = record.NewFollowingRecords(records, root.provider.Defaults)
	root.promptBasics = newPromptBasics(ports)
	root.thread = record.NewThreadStage(
		root.records, root.live.Running, ports.Placement, ports.PlacementOwner, ports.Ledger, ports.FooterDeclarer,
		ports.PlacementFolders, root.provider.Defaults, root.descriptors, root.levels, root.provider.Choices,
		relay.NewPrompts(&root.send), ports.PlacementTree, record.NewThreadStopper(&root.stopper), ports.Operations,
		root.live.Table, ports.Now,
	)
	root.capabilities = live.NewCapabilityStages(root.records, root.lookup)
	presence := lookup.NewPresence(records.Get)
	root.feeds = stream.NewFeedStages(
		ctx, ports.ChatTelemetry, ports.Ledger, ports.LedgerReader, ports.LedgerWindow, ports.Blobs,
		ports.PlacementTree, ports.HandoffTexts, root.transcript.Turns, presence, &root.watching,
	)
	root.ingest = ingest.NewIngest(
		presence, lookup.NewDirs(records.Get), ports.Ledger, ports.LedgerOwners, ports.LedgerDeadLetters,
		root.transcript.Payloads, ports.BlobNaming, root.feeds.Telemetry, root.promptBasics.desk, root.thread.Rename,
		root.feeds.Frames, root.promptBasics.sigils, root.promptBasics.injections, ports.Paths, ports.Home,
		root.live.Table, &root.resuming, root.live.Surfaces, root.agents, root.live.Locks,
	)
	root.watching.Bind(root.ingest.Watching)
	root.termwait = watch.NewTermwait(
		root.live.Table, ports.Ledger, ports.TerminalScreen, root.lookup.Get, relay.NewWaitPublisher(&root.changes),
		root.live.Locks, root.ingest.Watching,
	)
	root.runner = runner.NewRunner(
		root.ingest.Exiting, ports.Ledger, root.live.Table, root.live.Conns, root.live.Attached, root.live.Surfaces,
		root.live.Locks, ports.Terminal, relay.NewInjectionRecords(root.promptBasics.injections),
		root.promptBasics.desk.ReleaseRunner, relay.NewSnapshotTouch(&root.changes),
	)
	root.stop = runner.NewStopStages(
		ports.Ledger, root.live.Table, root.live.Conns, root.lookup, ports.Terminal,
		root.terminal.BracketedPaste.BracketedPaste, root.ingest.Watching.LiveDiff, root.runner.Ending,
		root.live.Background, root.live.Parks, root.live.Locks, root.live.Phases,
		relay.NewSnapshotTouch(&root.changes),
	)
	root.stopper.Bind(root.stop.Thread)
	root.sessions = session.NewResumeSessions(
		ports.Ledger, ports.LedgerOwners, root.live.Table, root.live.Background, root.runner.Ending, root.runner.Retirer,
		root.agents, relay.NewSnapshotTouch(&root.changes),
	)
	root.resuming.Bind(root.sessions)
	root.spawnRunner, err = launch.NewSpawnLifecycle(
		environment.Config{
			Home:           ports.Home,
			DaemonHost:     ports.DaemonHost,
			CrowbarBin:     ports.CrowbarBin,
			NoAPITransport: ports.NoAPITransport,
		},
		ports.BinPath, ports.Ledger, ports.Paths, ports.Terminal, ports.HookURL, ports.PromptTexts, root.agents,
		root.live.Conns, root.live.Table, root.live.Surfaces, root.live.Holds, root.live.Phases,
		relay.NewSnapshotTouch(&root.changes), root.records, root.following, root.provider.Choices, root.lookup,
		root.feeds.Handoff, relay.NewInjectionRecords(root.promptBasics.injections), root.levels, root.spawn.Injector,
		root.runner.Dirs, root.runner.Losses, root.runner.Exits, root.runner.Retirer, root.sessions.Origin,
		root.ingest.Hook, root.promptBasics.desk.Await, root.promptBasics.sigils.Guard, root.runner.Closing.ClaimEnd,
		root.termwait.Wake, root.thread.SetSelection,
	)
	if err != nil {
		return nil, fmt.Errorf("agent: spawn lifecycle: %w", err)
	}
	root.switching = runner.NewSwitchStages(
		ports.Ledger, ports.LedgerReader, root.live.Table, root.live.Holds, root.live.Phases, root.stop.Stale.Settle,
		root.provider.Choices, root.lookup, root.feeds.Windowing, root.runner.Displacing,
		root.spawnRunner.Runner.Spawn, root.thread.SetSurface, root.capabilities.Provider,
	)
	root.native = live.NewNativeView(
		root.live, root.runner.Handover, root.runner.Exits, ports.Terminal, ports.BinPath, ports.Ledger, root.records.Get,
		root.spawnRunner.Transport.AttachArgv, root.spawnRunner.Transport.ForSurface, root.spawnRunner.Watch,
		relay.NewSnapshotTouch(&root.changes),
	)
	root.compact = relocate.NewCompactStages(
		root.capabilities.Context.Of, ports.Ledger, root.live.Table, root.live.Conns, relay.NewSubmit(&root.send),
	)
	root.moves = relocate.NewMoveStages(
		ports.Ledger, ports.LedgerSweep, root.records, ports.Emitter, ports.DB, root.live.Holds, root.live.Table,
		root.live.Background, root.runner.Closing.Quit, root.thread, relay.NewSnapshotTouch(&root.changes),
		root.descriptors, lookup.NewOverrideCheck(root.descriptors), root.stop.Stale.Settle, root.runner.Dirs,
		ports.Paths, ports.Home,
	)
	root.unviewed = live.NewUnviewedEnd(ports.Ledger, root.live, root.runner.Ending)
	root.prompt = dispatch.NewPromptStages(
		root.records, root.following, root.live.Holds, root.live.Parks, ports.Ledger, ports.LedgerSweep, ports.Terminal,
		root.live.Table, root.live.Phases, root.live.Conns, root.live.Attached, root.lookup, root.agents, ports.Paths,
		root.runner.Ending, root.runner.Displacing, root.terminal.Screens, root.promptBasics.desk, root.promptBasics.sigils,
		root.promptBasics.injections, root.feeds.Briefing, root.thread, root.provider.Choices, root.termwait,
		root.capabilities.Provider.LastActive, deliver.NewPromptHomes(ports.Home),
		deliver.NewPromptSpawner(root.spawnRunner.Runner), deliver.NewPromptLosses(root.runner.Losses),
		deliver.NewPromptInterrupts(root.stop.Interrupter), deliver.NewReviveCarrier,
	)
	root.send.Bind(root.prompt.Prompt.Send)
	root.snapshot = watch.NewSnapshotStages(
		ports.Now().UnixMicro(), root.records, ports.LedgerReader, root.live.Phases, root.termwait, root.live.Table,
		root.live.Attached, root.feeds.Publishing.Announce,
	)
	root.changes.Bind(root.snapshot.Changes)
	return root, nil
}
