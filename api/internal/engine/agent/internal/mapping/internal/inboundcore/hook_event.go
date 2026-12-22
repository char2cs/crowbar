package inboundcore

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

func buildDelta(source payload.Payload[descriptor.Expr]) *canonical.MessageDelta {
	index, _ := source.Int(source.Fields["index"])
	final, _ := source.Bool(source.Fields["final"])
	return &canonical.MessageDelta{
		TurnID:    source.Get("turn_id"),
		MessageID: source.Get("message_id"),
		Index:     index,
		Sequenced: len(source.Fields["index"]) > 0,
		Final:     final,
		Text:      source.Get("text"),
	}
}

func buildPlan(
	steps *descriptor.StepsSpec,
	source payload.Payload[descriptor.Expr],
) (out []plan.Step) {
	if steps == nil || steps.Items == "" {
		return nil
	}
	rows := source.Objects(descriptor.Paths(steps.Items))
	out = make([]plan.Step, 0, len(rows))
	for _, row := range rows {
		text := source.Over(row).String(descriptor.Paths(steps.Text))
		if text == "" {
			continue
		}
		status := payload.Mapped(steps.StatusMap, source.Over(row).String(descriptor.Paths(steps.Status)))
		out = append(out, plan.Step{Text: text, Status: status})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func buildStep(
	source payload.Payload[descriptor.Expr],
	statusMap map[string]string,
) *plan.StepEvent {
	return &plan.StepEvent{
		ScopeID: source.Get("scope_id"),
		StepID:  source.Get("step_id"),
		Text:    source.Get("text"),
		Detail:  source.Get("detail"),
		Status:  payload.Mapped(statusMap, source.Get("status")),
	}
}

func buildSubagent(
	source payload.Payload[descriptor.Expr],
	statusMap map[string]string,
) (agent *subagent.Event) {
	agent = &subagent.Event{
		ID:        source.Get("scope_id"),
		AgentType: source.Get("agent_type"),
		Title:     source.Get("title"),
		Status:    payload.Mapped(statusMap, source.Get("status")),
		Result:    source.Get("result"),
	}
	tokens, hasTokens := source.Int(source.Fields["usage.tokens"])
	uses, hasUses := source.Int(source.Fields["usage.tool_uses"])
	duration, hasDuration := source.Int(source.Fields["usage.duration"])
	reportsUsage := hasTokens || hasUses || hasDuration
	if reportsUsage {
		agent.Usage = &subagent.Usage{
			Tokens:     int64(tokens),
			ToolUses:   int64(uses),
			DurationMs: int64(duration),
		}
	}
	return agent
}

func buildTaskReport(
	tasks *descriptor.RunningTasksSpec,
	source payload.Payload[descriptor.Expr],
) *subagent.TaskReport {
	if tasks == nil {
		return nil
	}
	rows := source.Objects(descriptor.Paths(tasks.Items))
	if rows == nil {
		return nil
	}
	running := make([]string, 0, len(rows))
	for _, row := range rows {
		if id := source.Over(row).String(descriptor.Paths(tasks.ID)); id != "" {
			running = append(running, id)
		}
	}
	return &subagent.TaskReport{Running: running}
}
