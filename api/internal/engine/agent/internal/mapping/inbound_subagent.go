package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

func buildSubagent(
	payload inboundHookPayload,
	statusMap map[string]string,
) (agent *model.SubagentEvent) {
	agent = &model.SubagentEvent{
		ID:        payload.get("scope_id"),
		AgentType: payload.get("agent_type"),
		Title:     payload.get("title"),
		Status:    mapped(statusMap, payload.get("status")),
		Result:    payload.get("result"),
	}
	tokens, hasTokens := Int(payload.decoded, payload.fields["usage.tokens"])
	uses, hasUses := Int(payload.decoded, payload.fields["usage.tool_uses"])
	duration, hasDuration := Int(payload.decoded, payload.fields["usage.duration"])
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
