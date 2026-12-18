package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shellstop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/hookdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Stages struct {
	Descriptors    *descriptor.Registry
	Levels         *permission.Levels
	Defaults       *provider.Level
	Gate           *provider.Descriptors
	Offers         *provider.Offers
	Choices        *provider.Choices
	Inventory      *discovery.Inventory
	Discovery      *discovery.Discovery
	Slash          *discovery.SlashProber
	Attachments    *attachment.Service
	Injector       *mcpinject.Injector
	Probes         *spawn.ProbeExecutor
	Launcher       port.Launcher
	Writer         hookdep.LockWriter
	Payloads       *payload.Payloads
	Turns          *fold.ReadTurns
	BracketedPaste *halt.StopBracketedPaste
	Screens        *prompt.TerminalScreens
	Live           Live
	Desk           *prompt.AnswerDesk
	Sigils         *prompt.SigilMarks
	Injections     *prompt.Injections
	Thread         *thread.Thread
	Capabilities   *capability.CapabilitiesContext
	Telemetry      *telemetry.Telemetry
	Fanout         *telemetry.Fanout
	Feed           *feed.Feed
	Frames         *feed.Frames
	Conversations  *conversation.Assembler
	Handoff        *handoff.Handoff
	Ingest         *ingest.Ingest
	Hook           *deadletter.IngestHook
	Termwait       *prompt.Termwait
	Exits          *exit.RunnerExitHandler
	Ender          *process.Ender
	Stop           *halt.StopThread
	Kill           *interrupt.KillThread
	Sessions       *session.ResumeSessions
	Spawner        *spawnrun.SpawnRunner
	Switching      *swaplaunch.SwitchProvider
	Resume         *resume.Chat
	Compact        *compact.Thread
	Shellstop      *shellstop.Stopper
	MoveRequest    *move.Request
	MoveCancel     *move.Cancel
	DueWatch       *due.Watch
	Reconcile      *reconcile.Boot
	Unviewed       *unviewed.End
	Prompt         *prompt.Prompt
	Revive         *revive.Launcher[prompt.Delivery]
	Answer         *prompt.AnswerChoice
	WaitAnswer     *prompt.TermwaitAnswer
	WaitCommands   *prompt.TermwaitCommands
	Snapshot       *store.Threads
	Records        *thread.RecordStore
}

type Live struct {
	Table      *live.RunnerLive
	Conns      *live.RunnerConns
	Surfaces   *thread.LiveSurfaces
	Attached   *thread.LiveAttached[*spawn.AliasDescriptor]
	Locks      *thread.LiveLocks
	Holds      *thread.LiveHolds
	Phases     *thread.LivePhases
	Background *thread.LiveBackground
	Running    *thread.LiveRunning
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
		Fanout: s.feeds.fanout, Feed: s.feeds.feed, Frames: s.feeds.frames, Conversations: s.feeds.conversations,
		Handoff: s.feeds.handoff, Ingest: s.ingest.ingest, Hook: s.ingest.hook, Termwait: s.termwait,
		Exits: s.runner.exits, Ender: s.runner.ender, Stop: s.stop.thread, Kill: s.stop.kill,
		Sessions: s.sessions.sessions, Spawner: s.spawnRunner.runner, Switching: s.switching.provider,
		Resume: s.switching.resume, Compact: s.compact.compact, Shellstop: s.compact.shellstop,
		MoveRequest: s.moves.request, MoveCancel: s.moves.cancel, DueWatch: s.moves.watch,
		Reconcile: s.moves.reconcile, Unviewed: s.unviewed, Prompt: s.prompt.prompt, Revive: s.prompt.revive, Answer: s.prompt.answer,
		WaitAnswer: s.prompt.termwaitAnswer, WaitCommands: s.prompt.termwaitCommands, Snapshot: s.snapshot, Records: s.records,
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
	in prompt.SpawnInput,
) launch.SpawnInput {
	return spawnInput(in)
}

func NewNoticeFailer(a *Agent) noticeFailer {
	return noticeFailer{locks: a.stages.live.locks, ingest: a.stages.ingest.ingest}
}

func NewOffLockEnder(a *Agent) offLockEnder {
	return offLockEnder{ender: a.stages.runner.ender, background: a.stages.live.background}
}

func NewRunnerLookup(
	a *Agent,
	owners port.LedgerOwners,
) runnerLookup {
	return runnerLookup{live: a.stages.live.table, owners: owners, threads: threadLookup{records: a.stages.records}}
}

func NewHookAgents(a *Agent) hookAgents {
	return a.stages.agents
}

func NewAttachmentRefs(
	paths port.Paths,
	home string,
) attachmentRefs {
	return attachmentRefs{paths: paths, home: home}
}

func NewFeedLedger(
	l port.Ledger,
	r port.LedgerReader,
	w port.LedgerWindow,
) feedLedger {
	return feedLedger{ledger: l, reader: r, window: w}
}

func NewDescriptorPlans() descriptorPlans {
	return newDescriptorPlans()
}

func NewAPITurnHooks(a *Agent) apiTurnHooks {
	return apiTurnHooks{hook: a.stages.ingest.hook}
}

func NewAttachmentText(paths port.Paths) attachmentText {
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

func NewPromptDisplacer(a *Agent) promptDisplacer {
	return promptDisplacer{ender: a.stages.runner.ender}
}

func NewPromptEndings(a *Agent) promptEndings {
	return promptEndings{ender: a.stages.runner.ender}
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
	return promptSpawner{runner: a.stages.spawnRunner.runner}
}

func NewPromptSubmitter(a *Agent) promptSubmitter {
	return promptSubmitter{root: a.stages}
}

func NewProviderScreens(a *Agent) providerScreens {
	return providerScreens{descriptors: a.stages.lookup}
}

func NewResumeSettler(l port.Ledger) resumeSettler {
	return resumeSettler{ledger: l}
}

func NewRunnerSurface(a *Agent) runnerSurface {
	return runnerSurface{surfaces: a.stages.live.surfaces, telemetry: a.stages.capabilities.telemetry}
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
	return turnRetirer{ingest: a.stages.ingest.ingest}
}

func NewTurnTraits(d *descriptor.Descriptor) turnTraits {
	return turnTraits{
		descriptor: d,
		answers:    mapping.NewAnswerRenderer(d),
		routing:    mapping.NewOutboundRouting(d),
	}
}

func NewPromptTraits(d *descriptor.Descriptor) promptTraits {
	return promptTraits{descriptor: d, origin: prompt.NewOrigin(d)}
}

func FollowingRecordsOf(a *Agent) followingRecords {
	return a.stages.following
}
