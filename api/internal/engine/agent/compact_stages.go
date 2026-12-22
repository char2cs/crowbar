package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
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
	submit := relay.NewSubmit(&root.send)
	context := root.capabilities.context
	text := shell.NewText(context.Of, relay.OutboundCall, live.table)
	return compactStages{
		compact:   compaction.New(context.Of, relay.OutboundCall, submit, live.table, live.conns),
		shellstop: shell.NewStopper(ports.Ledger, text, submit),
	}
}
