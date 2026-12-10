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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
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
	Locks          *transcript.Locks
	Writer         transcript.LockWriter
	Payloads       *transcript.Payloads
	Drafts         *transcript.RowDrafts
	BracketedPaste *lifecycle.StopBracketedPaste
	Screens        *prompt.TerminalScreens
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
		Locks: s.transcript.locks, Writer: s.transcript.writer, Payloads: s.transcript.payloads,
		Drafts: s.transcript.drafts, BracketedPaste: s.terminal.bracketedPaste, Screens: s.terminal.screens,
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
