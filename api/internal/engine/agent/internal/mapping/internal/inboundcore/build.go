package inboundcore

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/choicemap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/toolmap"
	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

func build(
	steps *descriptor.StepsSpec,
	tool toolmap.Specs,
	source payload.Payload[descriptor.Expr],
) (event modelcanonical.Event) {
	event = modelcanonical.Event{
		Kind:       source.Canonical,
		SessionID:  source.Get("session_id"),
		Message:    source.Get("message"),
		TurnID:     source.Get("turn_id"),
		TurnStatus: payload.Mapped(tool.Status, source.Get("turn_status")),
		Model:      source.Get("model"),
		Effort:     source.Get("effort"),
		Reason:     source.Get("reason"),
		Raw:        source.Decoded,
	}
	buildScoped(&event, source, tool)
	buildInterrupt(&event, source)
	buildContent(&event, source, steps, tool.Status)
	return event
}

func buildScoped(
	event *modelcanonical.Event,
	source payload.Payload[descriptor.Expr],
	tool toolmap.Specs,
) {
	switch source.Canonical {
	case descriptor.HookSessionStart:
		event.Reason = payload.Mapped(tool.Status, event.Reason)
	case descriptor.HookUserPrompt:
		event.Subagent = scope(source.Get("scope_id"))
	case descriptor.HookToolPre, descriptor.HookToolPost, descriptor.HookToolFail, descriptor.HookTerminalInput:
		event.Tool = toolmap.BuildTool(source, tool)
		event.Subagent = scope(source.Get("scope_id"))
	case descriptor.HookSubagentPre, descriptor.HookSubagentPost, descriptor.HookSubagentResult:
		event.Subagent = buildSubagent(source, tool.Status)
	case descriptor.HookPlanStep:
		event.Step = buildStep(source, tool.Status)
		event.Subagent = scope(event.Step.ScopeID)
	}
}

func buildInterrupt(
	event *modelcanonical.Event,
	source payload.Payload[descriptor.Expr],
) {
	switch source.Canonical {
	case descriptor.HookNotification:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptNotification, Detail: event.Message}
	case descriptor.HookPermission:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptPermission, Detail: event.Message}
		event.Choice = choicemap.PermissionChoice(source)
	case descriptor.HookElicitation:
		event.Interrupt = &modelcanonical.InterruptEvent{Kind: modelcanonical.InterruptElicitation, Detail: event.Message}
		event.Choice = choicemap.ElicitationChoice(source, event.Message)
	case descriptor.HookCompactPre, descriptor.HookCompactPost:
		event.Interrupt = &modelcanonical.InterruptEvent{
			Kind:     modelcanonical.InterruptCompaction,
			Detail:   source.Get("trigger"),
			Resolved: source.Canonical == descriptor.HookCompactPost,
		}
	}
}

func buildContent(
	event *modelcanonical.Event,
	source payload.Payload[descriptor.Expr],
	steps *descriptor.StepsSpec,
	statusMap map[string]string,
) {
	switch source.Canonical {
	case descriptor.HookMessageDelta, descriptor.HookReasoningDelta, descriptor.HookToolOutputDelta,
		descriptor.HookDiffUpdate:
		event.Delta = buildDelta(source)
	case descriptor.HookMessageComplete:
		event.Complete = &modelcanonical.MessageComplete{
			TurnID:    event.TurnID,
			MessageID: source.Get("message_id"),
			Text:      source.Get("text"),
			Phase:     source.Get("phase"),
		}
	case descriptor.HookPlanUpdate:
		event.Plan = buildPlan(steps, source)
	case descriptor.HookTurnFailed:
		kind, _ := source.Scalar(source.Fields["failure_kind"])
		event.Failure = &turn.Failure{
			Reason: source.Get("reason"),
			Detail: source.Get("detail"),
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

const jsonHookFormat = "json"

func decodeHook(
	d *descriptor.Descriptor,
	raw []byte,
	channel descriptor.Channel,
) (
	decoded map[string]any,
	err error,
) {
	format := d.HookFormat()
	if format != jsonHookFormat && channel != descriptor.ChannelAPI {
		return nil, fmt.Errorf("%w %q on %q", ErrUnsupportedFormat, format, d.ID)
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("agents: parse hook payload for %q: %w", d.ID, err)
	}
	return decoded, nil
}

func exprOf(path string) descriptor.Expr {
	return descriptor.Paths(path)
}

func ownsConversation(
	d *descriptor.Descriptor,
	source payload.Payload[descriptor.Expr],
) (
	field string,
	owned bool,
) {
	for _, required := range d.RequiredPayloadFields() {
		paths := exprOf(required)
		if source.Present(paths) && source.String(paths) == "" {
			return required, false
		}
	}
	return "", true
}
