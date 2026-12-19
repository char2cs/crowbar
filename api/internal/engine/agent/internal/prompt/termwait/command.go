package termwait

import (
	"cmp"
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Commands struct {
	runners live.Runners
	agents  port.HookAgents
	ledger  port.Ledger
}

func NewCommands(
	runners live.Runners,
	agents port.HookAgents,
	store port.Ledger,
) *Commands {
	return &Commands{runners: runners, agents: agents, ledger: store}
}

func (c *Commands) Settle(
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
		p transcript.AliasLedgerPrompt,
	) bool {
		return p.RunnerID == runner.ID && agent.Prompts.PromptIsCommand(cmp.Or(p.Dispatch, p.Text))
	}
	_, _, err = c.ledger.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		return transcript.LedgerSettleConsumed(st, runsCommand, transcript.LedgerReasonProviderBuiltin)
	})
	if err != nil {
		slog.ErrorContext(ctx, "agent: settle pending prompt", "chat_id", threadID, "err", err)
	}
}
