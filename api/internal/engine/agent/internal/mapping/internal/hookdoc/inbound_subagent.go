package hookdoc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func BuildSubagent(
	payload InboundHookPayload,
	statusMap map[string]string,
) (agent *model.SubagentEvent) {
	agent = &model.SubagentEvent{
		ID:        payload.Get("scope_id"),
		AgentType: payload.Get("agent_type"),
		Title:     payload.Get("title"),
		Status:    Mapped(statusMap, payload.Get("status")),
		Result:    payload.Get("result"),
	}
	tokens, hasTokens := mapvalue.Int(payload.Decoded, payload.Fields["usage.tokens"])
	uses, hasUses := mapvalue.Int(payload.Decoded, payload.Fields["usage.tool_uses"])
	duration, hasDuration := mapvalue.Int(payload.Decoded, payload.Fields["usage.duration"])
	reportsUsage := hasTokens || hasUses || hasDuration
	if reportsUsage {
		agent.Usage = &model.SubagentUsage{
			Tokens:     int64(tokens),
			ToolUses:   int64(uses),
			DurationMs: int64(duration),
		}
	}
	return agent
}
