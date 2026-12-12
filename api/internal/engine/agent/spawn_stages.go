package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type spawnStages struct {
	probes      *spawn.ProbeExecutor
	launcher    port.Launcher
	injector    *mcpinject.Injector
	attachments *attachment.Service
}

func newSpawnStages(
	ports Ports,
	wires mcpinject.Wires,
) spawnStages {
	return spawnStages{
		probes:   spawn.NewProbeExecutor(ports.BinPath, newProbeSlots().Acquire, probeCall),
		launcher: spawn.NewLauncher(),
		injector: mcpinject.New(
			ports.Servers,
			provider.NewToolSwitch(ports.ProviderPreferences),
			hookListener{url: ports.HookURL, home: ports.Home},
			mcpinject.NewRelayBindings(),
			wires,
		),
		attachments: attachment.New(func(threadID string) string {
			return ports.Paths.AttachmentsDir(ports.Home, threadID)
		}),
	}
}
