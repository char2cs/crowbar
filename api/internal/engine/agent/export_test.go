package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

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
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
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
		Descriptors: s.Descriptors, Levels: s.Levels, Defaults: s.Provider.Defaults, Gate: s.Provider.Gate,
		Offers: s.Provider.Offers, Choices: s.Provider.Choices, Inventory: s.Discovery.Inventory,
		Discovery: s.Discovery.Live, Slash: s.Discovery.Slash, Attachments: s.Spawn.Attachments,
		Injector: s.Spawn.Injector, Probes: s.Spawn.Probes, Launcher: s.Spawn.Launcher,
		Writer: s.Transcript.Writer, Payloads: s.Transcript.Payloads, Turns: s.Transcript.Turns,
		BracketedPaste: s.Terminal.BracketedPaste, Screens: s.Terminal.Screens,
		Live: Live{
			Table: s.Live.Table, Conns: s.Live.Conns, Surfaces: s.Live.Surfaces, Attached: s.Live.Attached, Locks: s.Live.Locks, Holds: s.Live.Holds,
			Phases: s.Live.Phases, Background: s.Live.Background, Running: s.Live.Running,
		},
		Desk: s.Desk, Sigils: s.Sigils, Injections: s.Injections,
		Thread: s.Thread, Capabilities: s.Capabilities.Context, Telemetry: s.Feeds.Telemetry,
		Feed: s.Feeds.Streaming, Frames: s.Feeds.Frames, Briefing: s.Feeds.Briefing, Windowing: s.Feeds.Windowing,
		Handoff: s.Feeds.Handoff, Hook: s.Ingest.Hook, Termwait: s.Termwait,
		Exits: s.Runner.Exits, Stop: s.Stop.Thread, Kill: s.Stop.Kill,
		Sessions: s.Sessions, Spawner: s.Lifecycle.Runner, Switching: s.Switching.Provider,
		Resume: s.Switching.Resume, Compact: s.Compact.Compact, Shellstop: s.Compact.Shellstop,
		MoveRequest: s.Moves.Request, MoveCancel: s.Stop.Moves, DueWatch: s.Moves.Watch,
		Reconcile: s.Moves.Reconcile, Unviewed: s.Unviewed, Prompt: s.Prompt.Prompt, Revive: s.Prompt.Revive, Answer: s.Prompt.Answer,
		WaitAnswer: s.Prompt.TermwaitAnswer, WaitCommands: s.Prompt.TermwaitCommands, Snapshot: s.Snapshot.Threads, Records: s.Records,
	}
}

func SlashError(
	ctx context.Context,
	err error,
) error {
	return slashError(ctx, err)
}
