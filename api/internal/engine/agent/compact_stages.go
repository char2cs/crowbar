package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type compactStages struct {
	compact   *lifecycle.CompactThread
	shellstop *lifecycle.ShellstopStopper
}

func newCompactStages(
	ports Ports,
	root *stages,
) compactStages {
	live := root.live
	prompts := promptSubmitter{root: root}
	context := root.capabilities.context
	text := lifecycle.NewShellstopText(context, outboundCalls(mapping.NewOutbound), live.table)
	return compactStages{
		compact:   lifecycle.NewCompactThread(context, outboundCalls(mapping.NewOutbound), prompts, live.table, live.conns),
		shellstop: lifecycle.NewShellstopStopper(ports.Ledger, text, prompts),
	}
}
