package hookdoc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func BuildPlan(
	steps *descriptor.StepsSpec,
	decoded map[string]any,
) (out []model.PlanStep) {
	if steps == nil || steps.Items == "" {
		return nil
	}
	rows := mapvalue.Objects(decoded, descriptor.Paths(steps.Items))
	out = make([]model.PlanStep, 0, len(rows))
	for _, row := range rows {
		text := mapfield.String(row, descriptor.Paths(steps.Text))
		if text == "" {
			continue
		}
		status := Mapped(steps.StatusMap, mapfield.String(row, descriptor.Paths(steps.Status)))
		out = append(out, model.PlanStep{Text: text, Status: status})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
