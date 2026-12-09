package prompt

import (
	"cmp"
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type TermwaitCommands struct {
	runners Runners
	agents  port.HookAgents
	ledger  port.Ledger
}

func NewTermwaitCommands(
	runners Runners,
	agents port.HookAgents,
	store port.Ledger,
) *TermwaitCommands {
	return &TermwaitCommands{runners: runners, agents: agents, ledger: store}
}

func (c *TermwaitCommands) Settle(
	ctx context.Context,
	threadID string,
) {
	runner, ok := c.runners.ByThread(threadID)
	if !ok {
		return
	}
	agent, err := c.agents.HookAgent(ctx, runner)
	if err != nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	runsCommand := func(
		p ledger.Prompt,
	) bool {
		return p.RunnerID == runner.ID && agent.Prompts.PromptIsCommand(cmp.Or(p.Dispatch, p.Text))
	}
	_, _, err = c.ledger.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.SettleConsumed(st, runsCommand, ledger.ReasonProviderBuiltin)
	})
	if err != nil {
		slog.ErrorContext(ctx, "agent: settle pending prompt", "chat_id", threadID, "err", err)
	}
}
