package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type compactStages struct {
	compact   compaction.Compaction
	shellstop shell.Stopper
}

func newCompactStages(
	ports Ports,
	root *stages,
) compactStages {
	live := root.live
	prompts := promptSubmitter{root: root}
	context := root.capabilities.context
	calls := outboundCalls(mapping.NewOutbound).OutboundCall
	text := shell.NewText(context.Of, calls, live.table)
	return compactStages{
		compact:   compaction.New(context.Of, calls, prompts.Submit, live.table, live.conns),
		shellstop: shell.NewStopper(ports.Ledger, text, prompts.Submit),
	}
}
