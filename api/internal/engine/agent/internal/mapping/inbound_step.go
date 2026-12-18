package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/plan"
)

func buildStep(
	payload inboundHookPayload,
	statusMap map[string]string,
) *plan.StepEvent {
	return &plan.StepEvent{
		ScopeID: payload.get("scope_id"),
		StepID:  payload.get("step_id"),
		Text:    payload.get("text"),
		Detail:  payload.get("detail"),
		Status:  mapped(statusMap, payload.get("status")),
	}
}
