package substrate

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type hookAgents struct {
	descriptors supplier.Descriptors
}

func NewHookAgents(
	descriptors supplier.Descriptors,
) port.HookAgents {
	return hookAgents{descriptors: descriptors}
}

func (h hookAgents) HookAgent(
	ctx context.Context,
	runner model.Runner,
) (
	port.HookAgent,
	error,
) {
	d, err := h.descriptors.Get(ctx, runner.ProviderID)
	if err != nil {
		return port.HookAgent{}, fmt.Errorf("agent: hook agent for %q: %w", runner.ProviderID, err)
	}
	answers := mapping.NewAnswerRenderer(d)
	routing := mapping.NewOutboundRouting(d)
	return port.HookAgent{
		Parser:    hookParser{inbound: mapping.NewInbound(d, injection.NewOrigin(d))},
		Telemetry: mapping.NewTelemetryParser(d),
		Answers:   answers,
		Prompts:   promptTraits{descriptor: d, origin: injection.NewOrigin(d)},
		Turns:     lookup.NewTurnTraits(d, answers, routing),
		Routing:   lookup.NewEventRouting(routing, mapping.NewOutbound(d)),
	}, nil
}
