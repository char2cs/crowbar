package probe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

type SpawnStages struct {
	Probes      spawn.ProbeExecutor
	Launcher    process.Launcher
	Injector    mcpinject.Injector
	Attachments attachment.Service
}

func NewSpawnStages(
	bin env.BinPath,
	servers env.Servers,
	hookURL hook.URL,
	home string,
	paths env.Paths,
	wires mcpinject.Wires,
	tools provider.ToolSwitch,
) SpawnStages {
	return SpawnStages{
		Probes:   spawn.NewProbeExecutor(bin, newProbeSlots().Acquire, probeCall),
		Launcher: spawn.NewLauncher(),
		Injector: mcpinject.New(
			servers,
			tools,
			hookListener{url: hookURL, home: home},
			mcpinject.NewRelayBindings(),
			wires,
		),
		Attachments: attachment.New(func(threadID string) string {
			return paths.AttachmentsDir(home, threadID)
		}),
	}
}
