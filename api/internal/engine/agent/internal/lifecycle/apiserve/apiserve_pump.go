package apiserve

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	refusalNoRecord = "Crowbar could not record this request."
	refusalNoAnswer = "No answer from Crowbar in time."

	refusalKeyDecline = "decline"
	refusalKeyDeny    = "deny"
)

type Pump interface {
	Run(
		ctx context.Context,
		runnerID string,
		providerID string,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	)
}

type pump struct {
	hooks   runner.TurnHooks
	answers runner.AnswerWaiter
	agents  port.HookAgents
	loss    conn.ConnlossHandler
}

func NewPump(
	hooks runner.TurnHooks,
	answers runner.AnswerWaiter,
	agents port.HookAgents,
	loss conn.ConnlossHandler,
) Pump {
	return &pump{hooks: hooks, answers: answers, agents: agents, loss: loss}
}

func (p *pump) Run(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
) {
	go p.consume(ctx, runnerID, providerID, conn)
}

func (p *pump) consume(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
) {
	defer p.loss.Lost(ctx, conn, runnerID)
	for event := range conn.Driver.Events() {
		p.handle(ctx, runnerID, providerID, conn, event)
	}
}

func (p *pump) handle(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
) {
	reply, ask, err := p.hooks.Hook(ctx, runnerID, providerID, event.Canonical, event.Raw)
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: place event", "err", err,
			"runner_id", runnerID, "event", event.Canonical)
		p.refuseUnrecorded(ctx, runnerID, providerID, conn, event)
		return
	}
	if event.AskID == nil {
		return
	}
	if len(reply) > 0 {
		p.write(ctx, runnerID, conn, event, reply)
		return
	}
	go p.awaitAndReply(ctx, runnerID, providerID, conn, event, ask)
}

func (p *pump) refuseUnrecorded(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
) {
	if event.AskID != nil {
		p.refuse(ctx, runnerID, providerID, conn, event, refusalNoRecord)
	}
}

func (p *pump) awaitAndReply(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
	ask string,
) {
	stdout, err := p.answers.Await(ctx, ask)
	if err != nil {
		return
	}
	if len(stdout) == 0 {
		p.refuse(ctx, runnerID, providerID, conn, event, refusalNoAnswer)
		return
	}
	p.write(ctx, runnerID, conn, event, stdout)
}

func (p *pump) refuse(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
	reason string,
) {
	agent, err := p.agents.HookAgent(ctx, model.Runner{ID: runnerID, ProviderID: providerID})
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: refusal agent", "err", err, "runner_id", runnerID)
		return
	}
	reply, err := agent.Answers.RenderAnswer(event.Canonical, event.Raw, answer.Decision{
		Key: refusalKey(event.Canonical), Reason: reason,
	})
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: render refusal", "err", err, "runner_id", runnerID)
		return
	}
	p.write(ctx, runnerID, conn, event, reply)
}

func (p *pump) write(
	ctx context.Context,
	runnerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
	reply []byte,
) {
	if err := conn.Driver.Reply(event.AskID, reply); err != nil {
		slog.WarnContext(ctx, "lifecycle: api transport: write reply", "err", err, "runner_id", runnerID)
	}
}

func refusalKey(
	event string,
) string {
	if event == canonical.HookElicitation {
		return refusalKeyDecline
	}
	return refusalKeyDeny
}
