package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

func buildStep(
	payload inboundHookPayload,
	statusMap map[string]string,
) *model.PlanStepEvent {
	return &model.PlanStepEvent{
		ScopeID: payload.get("scope_id"),
		StepID:  payload.get("step_id"),
		Text:    payload.get("text"),
		Detail:  payload.get("detail"),
		Status:  mapped(statusMap, payload.get("status")),
	}
}
