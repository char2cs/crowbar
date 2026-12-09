package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func build(
	canonical string,
	fields descriptor.FieldMap,
	steps *descriptor.StepsSpec,
	tool inboundToolSpecs,
	decoded map[string]any,
) (event model.CanonicalEvent) {
	payload := inboundHookPayload{canonical: canonical, fields: fields, decoded: decoded}
	event = model.CanonicalEvent{
		Kind:       canonical,
		SessionID:  payload.get("session_id"),
		Message:    payload.get("message"),
		TurnID:     payload.get("turn_id"),
		TurnStatus: mapped(tool.status, payload.get("turn_status")),
		Model:      payload.get("model"),
		Effort:     payload.get("effort"),
		Reason:     payload.get("reason"),
		Raw:        decoded,
	}
	buildScoped(&event, payload, tool)
	buildInterrupt(&event, payload)
	buildContent(&event, payload, steps, tool.status)
	return event
}

func buildScoped(
	event *model.CanonicalEvent,
	payload inboundHookPayload,
	tool inboundToolSpecs,
) {
	switch payload.canonical {
	case descriptor.HookSessionStart:
		event.Reason = mapped(tool.status, event.Reason)
	case descriptor.HookUserPrompt:
		event.Subagent = scope(payload.get("scope_id"))
	case descriptor.HookToolPre, descriptor.HookToolPost, descriptor.HookToolFail, descriptor.HookTerminalInput:
		event.Tool = buildTool(payload, tool)
		event.Subagent = scope(payload.get("scope_id"))
	case descriptor.HookSubagentPre, descriptor.HookSubagentPost, descriptor.HookSubagentResult:
		event.Subagent = buildSubagent(payload, tool.status)
	case descriptor.HookPlanStep:
		event.Step = buildStep(payload, tool.status)
		event.Subagent = scope(event.Step.ScopeID)
	}
}

func buildInterrupt(
	event *model.CanonicalEvent,
	payload inboundHookPayload,
) {
	switch payload.canonical {
	case descriptor.HookNotification:
		event.Interrupt = &model.InterruptEvent{Kind: model.InterruptNotification, Detail: event.Message}
	case descriptor.HookPermission:
		event.Interrupt = &model.InterruptEvent{Kind: model.InterruptPermission, Detail: event.Message}
		event.Choice = permissionChoice(payload)
	case descriptor.HookElicitation:
		event.Interrupt = &model.InterruptEvent{Kind: model.InterruptElicitation, Detail: event.Message}
		event.Choice = elicitationChoice(payload, event.Message)
	case descriptor.HookCompactPre, descriptor.HookCompactPost:
		event.Interrupt = &model.InterruptEvent{
			Kind:     model.InterruptCompaction,
			Detail:   payload.get("trigger"),
			Resolved: payload.canonical == descriptor.HookCompactPost,
		}
	}
}

func buildContent(
	event *model.CanonicalEvent,
	payload inboundHookPayload,
	steps *descriptor.StepsSpec,
	statusMap map[string]string,
) {
	switch payload.canonical {
	case descriptor.HookMessageDelta, descriptor.HookReasoningDelta, descriptor.HookToolOutputDelta,
		descriptor.HookDiffUpdate:
		event.Delta = buildDelta(payload)
	case descriptor.HookMessageComplete:
		event.Complete = &model.MessageComplete{
			TurnID:    event.TurnID,
			MessageID: payload.get("message_id"),
			Text:      payload.get("text"),
			Phase:     payload.get("phase"),
		}
	case descriptor.HookPlanUpdate:
		event.Plan = buildPlan(steps, payload.decoded)
	case descriptor.HookTurnFailed:
		kind, _ := Scalar(payload.decoded, payload.fields["failure_kind"])
		event.Failure = &model.TurnFailure{
			Reason: payload.get("reason"),
			Detail: payload.get("detail"),
			Kind:   statusMap[kind],
		}
	}
}

func scope(id string) *model.SubagentEvent {
	if id == "" {
		return nil
	}
	return &model.SubagentEvent{ID: id}
}
