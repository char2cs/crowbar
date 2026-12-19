package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/origin"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type hookAgents struct {
	descriptors descriptorLookup
}

func (h hookAgents) HookAgent(
	ctx context.Context,
	runner session.Runner,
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
		Parser:    hookParser{inbound: mapping.NewInbound(d, origin.NewMatcher(d))},
		Telemetry: mapping.NewTelemetryParser(d),
		Answers:   answers,
		Prompts:   promptTraits{descriptor: d, origin: origin.NewMatcher(d)},
		Turns:     turnTraits{descriptor: d, answers: answers, routing: routing},
		Routing:   eventRouting{routing: routing, outbound: mapping.NewOutbound(d)},
	}, nil
}
