package mapping

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func buildPlan(
	steps *descriptor.StepsSpec,
	decoded map[string]any,
) (out []model.PlanStep) {
	if steps == nil || steps.Items == "" {
		return nil
	}
	rows := Objects(decoded, descriptor.Paths(steps.Items))
	out = make([]model.PlanStep, 0, len(rows))
	for _, row := range rows {
		text := String(row, descriptor.Paths(steps.Text))
		if text == "" {
			continue
		}
		status := mapped(steps.StatusMap, String(row, descriptor.Paths(steps.Status)))
		out = append(out, model.PlanStep{Text: text, Status: status})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
