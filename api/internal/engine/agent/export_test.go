package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Stages struct {
	Descriptors *descriptor.Registry
	Levels      *lifecycle.PermissionLevels
	Defaults    *provider.Level
	Gate        *provider.Descriptors
	Offers      *provider.Offers
	Choices     *provider.Choices
	Inventory   *discovery.Inventory
	Discovery   *discovery.Discovery
	Slash       *discovery.SlashProber
	Attachments *attachment.Service
	Injector    *mcpinject.Injector
	Probes      *spawn.ProbeExecutor
	Launcher    port.Launcher
	Locks       *transcript.Locks
	Writer      transcript.LockWriter
	Payloads    *transcript.Payloads
	Drafts      *transcript.RowDrafts
}

func StagesOf(
	a *Agent,
) Stages {
	s := a.stages
	return Stages{
		Descriptors: s.descriptors, Levels: s.levels, Defaults: s.defaults, Gate: s.gate, Offers: s.offers,
		Choices: s.choices, Inventory: s.inventory, Discovery: s.discovery, Slash: s.slash,
		Attachments: s.attachments, Injector: s.injector, Probes: s.probes, Launcher: s.launcher,
		Locks: s.locks, Writer: s.writer, Payloads: s.payloads, Drafts: s.drafts,
	}
}

func SelectPath(
	values []any,
	path string,
) []any {
	return newPathSelector().Select(values, path)
}

func FieldPath(
	row map[string]any,
	path string,
) any {
	return newPathSelector().Field(row, path)
}
