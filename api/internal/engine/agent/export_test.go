package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Stages struct {
	Descriptors    *descriptor.Registry
	Levels         *lifecycle.PermissionLevels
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
	Writer         transcript.LockWriter
	Payloads       *transcript.Payloads
	Turns          *transcript.ReadTurns
	BracketedPaste *lifecycle.StopBracketedPaste
	Screens        *prompt.TerminalScreens
	Live           Live
	Desk           *prompt.AnswerDesk
	Sigils         *prompt.SigilMarks
	Injections     *prompt.Injections
	Thread         *thread.Thread
	Capabilities   *lifecycle.CapabilitiesContext
	Telemetry      *snapshot.Telemetry
	Fanout         *snapshot.Fanout
	Feed           *snapshot.Feed
	Frames         *snapshot.Frames
	Conversations  *snapshot.ConversationAssembler
	Handoff        *snapshot.Handoff
	Ingest         *transcript.Ingest
	Hook           *transcript.IngestHook
	Termwait       *prompt.Termwait
	Exits          *lifecycle.RunnerExitHandler
	Ender          *lifecycle.ProcessEnder
	Stop           *lifecycle.StopThread
	Kill           *lifecycle.KillThread
	Sessions       *lifecycle.ResumeSessions
	Spawner        *lifecycle.SpawnRunner
	Switching      *lifecycle.SwitchProvider
	Resume         *lifecycle.ResumeChat
	Compact        *lifecycle.CompactThread
	Shellstop      *lifecycle.ShellstopStopper
	MoveRequest    *lifecycle.MoveRequest
	MoveCancel     *lifecycle.MoveCancel
	DueWatch       *lifecycle.DueWatch
	Reconcile      *lifecycle.ReconcileBoot
	Unviewed       *lifecycle.UnviewedEnd
	Prompt         *prompt.Prompt
	Revive         *lifecycle.ReviveLauncher[prompt.Delivery]
	Answer         *prompt.AnswerChoice
	WaitAnswer     *prompt.TermwaitAnswer
	WaitCommands   *prompt.TermwaitCommands
	Snapshot       *snapshot.Threads
}

type Live struct {
	Table      *lifecycle.RunnerLive
	Conns      *lifecycle.RunnerConns
	Surfaces   *thread.LiveSurfaces
	Locks      *thread.LiveLocks
	Phases     *thread.LivePhases
	Background *thread.LiveBackground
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
			Table: s.live.table, Conns: s.live.conns, Surfaces: s.live.surfaces, Locks: s.live.locks,
			Phases: s.live.phases, Background: s.live.background,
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
		WaitAnswer: s.prompt.termwaitAnswer, WaitCommands: s.prompt.termwaitCommands, Snapshot: s.snapshot,
	}
}

func ProbeSlotLimit() int {
	return maxProbeProcesses
}

func NewProbeSlots() interface {
	Acquire(ctx context.Context) (release func(), err error)
} {
	return newProbeSlots()
}

func JSONRPCStdio(
	process port.Process,
) protocol.JSONRPCStdio {
	return jsonrpcStdio(process)
}

func SpawnInput(
	in prompt.SpawnInput,
) lifecycle.SpawnInput {
	return spawnInput(in)
}
