package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shellstop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type compactStages struct {
	compact   *compact.Thread
	shellstop *shellstop.Stopper
}

func newCompactStages(
	ports Ports,
	root *stages,
) compactStages {
	live := root.live
	prompts := promptSubmitter{root: root}
	context := root.capabilities.context
	text := shellstop.NewText(context, outboundCalls(mapping.NewOutbound), live.table)
	return compactStages{
		compact:   compact.NewThread(context, outboundCalls(mapping.NewOutbound), prompts, live.table, live.conns),
		shellstop: shellstop.NewStopper(ports.Ledger, text, prompts),
	}
}
