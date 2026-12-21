package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type compactStages struct {
	compact   invoke.Compaction
	shellstop invoke.ShellStopper
}

func newCompactStages(
	ports Ports,
	root *stages,
) compactStages {
	live := root.live
	prompts := promptSubmitter{root: root}
	context := root.capabilities.context
	calls := outboundCalls(mapping.NewOutbound).OutboundCall
	text := invoke.NewShellText(context.Of, calls, live.table)
	return compactStages{
		compact:   invoke.NewCompaction(context.Of, calls, prompts.Submit, live.table, live.conns),
		shellstop: invoke.NewShellStopper(ports.Ledger, text, prompts.Submit),
	}
}
