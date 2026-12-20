package hookdoc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/plan"
)

func BuildStep(
	payload Payload,
	statusMap map[string]string,
) *plan.StepEvent {
	return &plan.StepEvent{
		ScopeID: payload.Get("scope_id"),
		StepID:  payload.Get("step_id"),
		Text:    payload.Get("text"),
		Detail:  payload.Get("detail"),
		Status:  Mapped(statusMap, payload.Get("status")),
	}
}
