package inboundcore

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/choicemap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/hookdoc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/toolmap"
	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
)

func build(
	canonical string,
	fields descriptor.FieldMap,
	steps *descriptor.StepsSpec,
	tool toolmap.Specs,
	decoded map[string]any,
) (event modelcanonical.Event) {
	payload := hookdoc.Payload{Canonical: canonical, Fields: fields, Decoded: decoded}
	event = modelcanonical.Event{
		Kind:       canonical,
		SessionID:  payload.Get("session_id"),
		Message:    payload.Get("message"),
		TurnID:     payload.Get("turn_id"),
		TurnStatus: hookdoc.Mapped(tool.Status, payload.Get("turn_status")),
		Model:      payload.Get("model"),
		Effort:     payload.Get("effort"),
		Reason:     payload.Get("reason"),
		Raw:        decoded,
	}
	buildScoped(&event, payload, tool)
	buildInterrupt(&event, payload)
	buildContent(&event, payload, steps, tool.Status)
	return event
}

func buildScoped(
	event *modelcanonical.Event,
	payload hookdoc.Payload,
	tool toolmap.Specs,
) {
	switch payload.Canonical {
	case descriptor.HookSessionStart:
		event.Reason = hookdoc.Mapped(tool.Status, event.Reason)
	case descriptor.HookUserPrompt:
		event.Subagent = scope(payload.Get("scope_id"))
	case descriptor.HookToolPre, descriptor.HookToolPost, descriptor.HookToolFail, descriptor.HookTerminalInput:
		event.Tool = toolmap.BuildTool(payload, tool)
		event.Subagent = scope(payload.Get("scope_id"))
	case descriptor.HookSubagentPre, descriptor.HookSubagentPost, descriptor.HookSubagentResult:
		event.Subagent = hookdoc.BuildSubagent(payload, tool.Status)
	case descriptor.HookPlanStep:
		event.Step = hookdoc.BuildStep(payload, tool.Status)
		event.Subagent = scope(event.Step.ScopeID)
	}
}

func buildInterrupt(
	event *modelcanonical.Event,
	payload hookdoc.Payload,
) {
	switch payload.Canonical {
	case descriptor.HookNotification:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptNotification, Detail: event.Message}
	case descriptor.HookPermission:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptPermission, Detail: event.Message}
		event.Choice = choicemap.PermissionChoice(payload)
	case descriptor.HookElicitation:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptElicitation, Detail: event.Message}
		event.Choice = choicemap.ElicitationChoice(payload, event.Message)
	case descriptor.HookCompactPre, descriptor.HookCompactPost:
		event.Interrupt = &modelcanonical.InterruptEvent{
			Kind:     modelcanonical.InterruptCompaction,
			Detail:   payload.Get("trigger"),
			Resolved: payload.Canonical == descriptor.HookCompactPost,
		}
	}
}

func buildContent(
	event *modelcanonical.Event,
	payload hookdoc.Payload,
	steps *descriptor.StepsSpec,
	statusMap map[string]string,
) {
	switch payload.Canonical {
	case descriptor.HookMessageDelta, descriptor.HookReasoningDelta, descriptor.HookToolOutputDelta,
		descriptor.HookDiffUpdate:
		event.Delta = hookdoc.BuildDelta(payload)
	case descriptor.HookMessageComplete:
		event.Complete = &modelcanonical.MessageComplete{
			TurnID:    event.TurnID,
			MessageID: payload.Get("message_id"),
			Text:      payload.Get("text"),
			Phase:     payload.Get("phase"),
		}
	case descriptor.HookPlanUpdate:
		event.Plan = hookdoc.BuildPlan(steps, payload.Decoded)
	case descriptor.HookTurnFailed:
		kind, _ := mapfield.Scalar(payload.Decoded, payload.Fields["failure_kind"])
		event.Failure = &turn.Failure{
			Reason: payload.Get("reason"),
			Detail: payload.Get("detail"),
			Kind:   statusMap[kind],
		}
	}
}

func scope(id string) *subagent.Event {
	if id == "" {
		return nil
	}
	return &subagent.Event{ID: id}
}
