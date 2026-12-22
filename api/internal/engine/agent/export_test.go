package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termcommand"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	modelstore "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/paste"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	swapprovider "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter/ledgerlock"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/window"
)

type Stages struct {
	Descriptors    descriptor.Registry
	Levels         permission.Levels
	Defaults       provider.Level
	Gate           provider.Descriptors
	Offers         provider.Offers
	Choices        provider.Choices
	Inventory      discovery.Inventory
	Discovery      discovery.Discovery
	Slash          discovery.SlashProber
	Attachments    attachment.Service
	Injector       mcpinject.Injector
	Probes         spawn.ProbeExecutor
	Launcher       process.Launcher
	Writer         ledgerlock.LockWriter
	Payloads       payload.Store
	Turns          chatlog.ReadTurns
	BracketedPaste paste.Bracketed
	Screens        typed.Screens
	Live           Live
	Desk           *answer.Desk
	Sigils         typed.Marks
	Injections     injection.Registry
	Thread         *thread.Thread
	Capabilities   capability.Lookup
	Telemetry      telemetry.Telemetry
	Feed           access.Streaming
	Frames         access.Frames
	Briefing       conversation.Briefing
	Windowing      conversation.Windowing
	Handoff        handoff.Handoff
	Hook           deadletter.IngestHook
	Termwait       termwait.Watcher
	Exits          exit.RunnerExitHandler
	Stop           halt.Thread
	Kill           interrupt.KillThread
	Sessions       session.ResumeSessions
	Spawner        spawnrun.Runner
	Switching      swapprovider.Provider
	Resume         resume.Chat
	Compact        compaction.Compaction
	Shellstop      shell.Stopper
	MoveRequest    command.Request
	MoveCancel     command.Cancel
	DueWatch       due.Watch
	Reconcile      reconcile.Boot
	Unviewed       unviewed.Unviewing
	Prompt         *prompt.Prompt
	Revive         *revive.Launcher[modeldelivery.Plan[*mapping.AliasDescriptor]]
	Answer         answer.Responder
	WaitAnswer     termanswer.Answerer
	WaitCommands   termcommand.Commands
	Snapshot       store.Threads
	Records        *modelstore.Store
}

type Live struct {
	Table      table.Table[runnerexit.Exit]
	Conns      registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Surfaces   presence.Surfaces
	Attached   binding.Attached[*spawn.AliasDescriptor]
	Locks      exclusion.Locks
	Holds      lease.Holds
	Phases     progress.Phases
	Background presence.Background
	Running    presence.Running
}

func StagesOf(
	a *Agent,
) Stages {
	s := a.stages
	return Stages{
		Descriptors: s.descriptors, Levels: s.levels, Defaults: s.provider.defaults, Gate: s.provider.gate,
		Offers: s.provider.offers, Choices: s.provider.choices, Inventory: s.discovery.inventory,
		Discovery: s.discovery.live, Slash: s.discovery.slash, Attachments: s.spawn.attachments,
		Injector: s.spawn.injector, Probes: s.spawn.probes, Launcher: s.spawn.launcher,
		Writer: s.transcript.writer, Payloads: s.transcript.payloads, Turns: s.transcript.turns,
		BracketedPaste: s.terminal.bracketedPaste, Screens: s.terminal.screens,
		Live: Live{
			Table: s.live.table, Conns: s.live.conns, Surfaces: s.live.surfaces, Attached: s.live.attached, Locks: s.live.locks, Holds: s.live.holds,
			Phases: s.live.phases, Background: s.live.background, Running: s.live.running,
		},
		Desk: s.promptBasics.desk, Sigils: s.promptBasics.sigils, Injections: s.promptBasics.injections,
		Thread: s.thread, Capabilities: s.capabilities.context, Telemetry: s.feeds.telemetry,
		Feed: s.feeds.streaming, Frames: s.feeds.frames, Briefing: s.feeds.briefing, Windowing: s.feeds.windowing,
		Handoff: s.feeds.handoff, Hook: s.ingest.hook, Termwait: s.termwait,
		Exits: s.runner.exits, Stop: s.stop.thread, Kill: s.stop.kill,
		Sessions: s.sessions.sessions, Spawner: s.spawnRunner.Runner, Switching: s.switching.provider,
		Resume: s.switching.resume, Compact: s.compact.compact, Shellstop: s.compact.shellstop,
		MoveRequest: s.moves.request, MoveCancel: s.moves.cancel, DueWatch: s.moves.watch,
		Reconcile: s.moves.reconcile, Unviewed: s.unviewed, Prompt: s.prompt.prompt, Revive: s.prompt.revive, Answer: s.prompt.answer,
		WaitAnswer: s.prompt.termwaitAnswer, WaitCommands: s.prompt.termwaitCommands, Snapshot: s.snapshot.threads, Records: s.records,
	}
}

func SlashError(
	ctx context.Context,
	err error,
) error {
	return slashError(ctx, err)
}

func ProbeSlotLimit() int {
	return maxProbeProcesses
}

func NewProbeSlots() interface {
	Acquire(ctx context.Context) (release func(), err error)
} {
	return newProbeSlots()
}

func SpawnInput(
	in modeldelivery.SpawnInput,
) step.Input {
	return spawnInput(in)
}

func NewNoticeFailer(a *Agent) noticeFailer {
	return noticeFailer{locks: a.stages.live.locks, ingest: a.stages.ingest.watching}
}

func NewOffLockEnder(a *Agent) offLockEnder {
	return offLockEnder{ender: a.stages.runner.ending, background: a.stages.live.background}
}

func NewRunnerLookup(
	a *Agent,
	owners ledger.Owners,
) runnerLookup {
	return runnerLookup{live: a.stages.live.table, owners: owners, threads: threadLookup{records: a.stages.records}}
}

func NewHookAgents(a *Agent) hookAgents {
	return a.stages.agents
}

func NewAttachmentRefs(
	paths env.Paths,
	home string,
) attachmentRefs {
	return attachmentRefs{paths: paths, home: home}
}

func NewFeedLedger(
	l ledger.Ledger,
	r ledger.Reader,
	w window.Trimmer,
) feedLedger {
	return feedLedger{ledger: l, reader: r, window: w}
}

func NewDescriptorPlans() descriptorPlans {
	return newDescriptorPlans()
}

func NewAPITurnHooks(a *Agent) apiTurnHooks {
	return apiTurnHooks{hook: a.stages.ingest.hook}
}

func NewAttachmentText(paths env.Paths) attachmentText {
	return attachmentText{paths: paths}
}

func NewDescriptorLookup(a *Agent) descriptorLookup {
	return a.stages.lookup
}

func NewFeedDrafts(a *Agent) feedDrafts {
	return feedDrafts{root: a.stages}
}

func NewInjectionRecords(a *Agent) injectionRecords {
	return injectionRecords{injections: a.stages.promptBasics.injections}
}

func NewMovePrepares() movePrepares {
	return movePrepares(movePrepare)
}

func NewOutboundCalls() outboundCalls {
	return outboundCalls(mapping.NewOutbound)
}

func NewPromptAPI(a *Agent) promptAPI {
	return promptAPI{conns: a.stages.live.conns}
}

func NewPromptAttached(a *Agent) promptAttached {
	return promptAttached{attached: a.stages.live.attached}
}

func NewTerminalAttached(a *Agent) terminalAttached {
	return terminalAttached{attached: a.stages.live.attached}
}

func NewPromptDisplacer(a *Agent) promptDisplacer {
	return promptDisplacer{ender: a.stages.runner.displacing}
}

func NewPromptEndings(a *Agent) promptEndings {
	return promptEndings{ender: a.stages.runner.ending}
}

func NewPromptHomes(home string) promptHomes {
	return promptHomes{home: home}
}

func NewPromptInterrupts(a *Agent) promptInterrupts {
	return promptInterrupts{interrupter: a.stages.stop.interrupter}
}

func NewPromptLosses(a *Agent) promptLosses {
	return promptLosses{losses: a.stages.runner.losses}
}

func NewPromptSpawner(a *Agent) promptSpawner {
	return promptSpawner{runner: a.stages.spawnRunner.Runner}
}

func NewPromptSubmitter(a *Agent) promptSubmitter {
	return promptSubmitter{root: a.stages}
}

func NewProviderScreens(a *Agent) providerScreens {
	return providerScreens{descriptors: a.stages.lookup}
}

func NewResumeSettler(l ledger.Ledger) resumeSettler {
	return resumeSettler{ledger: l}
}

func NewRunnerSurface(a *Agent) runnerSurface {
	return runnerSurface{surfaces: a.stages.live.surfaces}
}

func NewRunnerTurns(a *Agent) runnerTurns {
	return runnerTurns{root: a.stages}
}

func NewSelectionCatalog() selectionCatalog {
	return newSelectionCatalog()
}

func NewSelectionPlan(a *Agent) selectionPlan {
	return selectionPlan{resolver: permission.NewSelectionResolver(newSelectionCatalog(), a.stages.levels)}
}

func NewSnapshotTouch(a *Agent) snapshotTouch {
	return snapshotTouch{root: a.stages}
}

func NewSpawnTokens(a *Agent) spawnTokens {
	return spawnTokens{injector: a.stages.spawn.injector}
}

func NewTerminalScreens(d *descriptor.Descriptor) terminalScreens {
	return terminalScreens{descriptor: d}
}

func NewTerminalWaits(a *Agent) terminalWaits {
	return terminalWaits{termwait: a.stages.termwait}
}

func NewThreadContexts(a *Agent) threadContexts {
	return threadContexts{handoff: a.stages.feeds.handoff}
}

func NewThreadSettings(a *Agent) threadSettings {
	return threadSettings{thread: a.stages.thread}
}

func NewThreadStopper(a *Agent) threadStopper {
	return threadStopper{root: a.stages}
}

func NewThreadTitles(a *Agent) threadTitles {
	return threadTitles{thread: a.stages.thread}
}

func NewTurnRetirer(a *Agent) turnRetirer {
	return turnRetirer{ingest: a.stages.ingest.exiting}
}

func NewTurnTraits(d *descriptor.Descriptor) turnTraits {
	return turnTraits{
		descriptor: d,
		answers:    mapping.NewAnswerRenderer(d),
		routing:    mapping.NewOutboundRouting(d),
	}
}

func NewPromptTraits(d *descriptor.Descriptor) promptTraits {
	return promptTraits{descriptor: d, origin: injection.NewOrigin(d)}
}

func FollowingRecordsOf(a *Agent) followingRecords {
	return a.stages.following
}
