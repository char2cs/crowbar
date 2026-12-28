package termcommand

import (
	"cmp"
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type commanding struct {
	byThread func(threadID string) (runner model.Runner, ok bool)
	agents   port.HookAgents
	ledger   ledgerport.Ledger
}

func NewCommands(
	byThread func(threadID string) (runner model.Runner, ok bool),
	agents port.HookAgents,
	store ledgerport.Ledger,
) Commands {
	return &commanding{byThread: byThread, agents: agents, ledger: store}
}

func (c *commanding) Settle(
	ctx context.Context,
	threadID string,
) {
	runner, ok := c.byThread(threadID)
	if !ok {
		return
	}
	agent, err := c.agents.HookAgent(ctx, runner)
	if err != nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	runsCommand := func(
		p prompt.Prompt,
	) bool {
		typedHere := p.RunnerID == runner.ID && p.Delivery == prompt.DeliveryType
		return typedHere && agent.Prompts.PromptIsCommand(cmp.Or(p.Dispatch, p.Text))
	}
	_, _, err = c.ledger.Do(ctx, threadID, func(
		st modelledger.State,
	) (
		[]modelledger.Row,
		error,
	) {
		return prompt.SettleConsumed(st, runsCommand, prompt.ReasonProviderBuiltin)
	})
	if err != nil {
		slog.ErrorContext(ctx, "agent: settle pending prompt", "chat_id", threadID, "err", err)
	}
}
