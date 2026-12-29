package relay

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

const (
	refusalNoRecord = "Crowbar could not record this request."
	refusalNoAnswer = "No answer from Crowbar in time."

	refusalKeyDecline = "decline"
	refusalKeyDeny    = "deny"
)

type pumping struct {
	hook   func(ctx context.Context, runnerID, providerID, event string, raw []byte) (reply []byte, held answerport.Waiter, err error)
	agents port.HookAgents
	lost   func(ctx context.Context, conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor], runnerID string)
}

func NewPump(
	hook func(ctx context.Context, runnerID, providerID, event string, raw []byte) (reply []byte, held answerport.Waiter, err error),
	agents port.HookAgents,
	lost func(ctx context.Context, conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor], runnerID string),
) Pump {
	return &pumping{hook: hook, agents: agents, lost: lost}
}

func (p *pumping) Run(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
) {
	go p.consume(ctx, runnerID, providerID, conn)
}

func (p *pumping) consume(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
) {
	defer p.lost(ctx, conn, runnerID)
	for event := range conn.Driver.Events() {
		p.handle(ctx, runnerID, providerID, conn, event)
	}
}

func (p *pumping) handle(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
) {
	reply, held, err := p.hook(ctx, runnerID, providerID, event.Canonical, event.Raw)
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
	if held == nil {
		p.refuse(ctx, runnerID, providerID, conn, event, refusalNoAnswer)
		return
	}
	go p.awaitAndReply(ctx, runnerID, providerID, conn, event, held)
}

func (p *pumping) refuseUnrecorded(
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

func (p *pumping) awaitAndReply(
	ctx context.Context,
	runnerID string,
	providerID string,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	event protocol.ApidriverEvent,
	held answerport.Waiter,
) {
	stdout, err := held.Await(ctx)
	if err != nil {
		return
	}
	if len(stdout) == 0 {
		p.refuse(ctx, runnerID, providerID, conn, event, refusalNoAnswer)
		return
	}
	p.write(ctx, runnerID, conn, event, stdout)
}

func (p *pumping) refuse(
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

func (p *pumping) write(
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
