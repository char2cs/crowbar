package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	threadthread "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func newThread(
	ports Ports,
	root *stages,
) *threadthread.Thread {
	return threadthread.New(thread.Deps{
		Records:   root.records,
		Running:   root.live.running,
		Placement: ports.Placement,
		Owners:    ports.PlacementOwner,
		Ledger:    ports.Ledger,
		Footers:   ports.FooterDeclarer,
		Roots:     ports.PlacementFolders,
		Permissions: permissionSettings{
			defaults:    root.provider.defaults,
			descriptors: root.descriptors,
			levels:      root.levels,
		},
		Providers:  root.provider.choices,
		Prompts:    promptSubmitter{root: root},
		Subtree:    ports.PlacementTree,
		Stopper:    threadStopper{root: root},
		Operations: ports.Operations,
		Runners:    root.live.table,
		Now:        ports.Now,
	})
}
