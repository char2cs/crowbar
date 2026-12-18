package hookdoc

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

func BuildStep(
	payload InboundHookPayload,
	statusMap map[string]string,
) *model.PlanStepEvent {
	return &model.PlanStepEvent{
		ScopeID: payload.Get("scope_id"),
		StepID:  payload.Get("step_id"),
		Text:    payload.Get("text"),
		Detail:  payload.Get("detail"),
		Status:  Mapped(statusMap, payload.Get("status")),
	}
}
