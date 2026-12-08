package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func mapPlan(
	st ledger.State,
	ev model.CanonicalEvent,
	src RowSource,
	scope string,
) (
	[]ledger.Row,
	error,
) {
	items := make([]ledger.PlanItem, 0, len(ev.Plan))
	for _, step := range ev.Plan {
		items = append(items, ledger.PlanItem{Text: step.Text, Status: step.Status})
	}
	turnID, _ := turnFor(st, src, scope, ev.TurnID)
	row, err := ledger.NewRow(ledger.KindPlan, turnID, scope, ledger.Plan{Op: ledger.PlanReplace, Items: items})
	return []ledger.Row{row}, err
}

func mapPlanStep(
	st ledger.State,
	ev model.CanonicalEvent,
	src RowSource,
	scope string,
) (
	[]ledger.Row,
	error,
) {
	step := ev.Step
	if step == nil || step.StepID == "" {
		return nil, nil
	}
	turnID, _ := turnFor(st, src, scope, ev.TurnID)
	row, err := ledger.NewRow(ledger.KindPlan, turnID, scope, ledger.Plan{Op: ledger.PlanUpsert, Items: []ledger.PlanItem{{
		ID: step.StepID, Text: step.Text, Detail: step.Detail, Status: step.Status,
	}}})
	return []ledger.Row{row}, err
}
