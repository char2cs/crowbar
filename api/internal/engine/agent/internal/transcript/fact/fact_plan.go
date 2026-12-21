package fact

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func MapPlan(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
	scope string,
) (
	[]modelledger.Row,
	error,
) {
	items := make([]ledger.PlanItem, 0, len(ev.Plan))
	for _, step := range ev.Plan {
		items = append(items, ledger.PlanItem{Text: step.Text, Status: step.Status})
	}
	turnID, _ := turn.For(st, src, scope, ev.TurnID)
	row, err := modelledger.NewRow(ledger.KindPlan, turnID, scope, ledger.Plan{Op: ledger.PlanReplace, Items: items})
	return []modelledger.Row{row}, err
}

func MapPlanStep(
	st modelledger.State,
	ev canonical.Event,
	src row.Source,
	scope string,
) (
	[]modelledger.Row,
	error,
) {
	step := ev.Step
	if step == nil || step.StepID == "" {
		return nil, nil
	}
	turnID, _ := turn.For(st, src, scope, ev.TurnID)
	row, err := modelledger.NewRow(ledger.KindPlan, turnID, scope, ledger.Plan{Op: ledger.PlanUpsert, Items: []ledger.PlanItem{{
		ID: step.StepID, Text: step.Text, Detail: step.Detail, Status: step.Status,
	}}})
	return []modelledger.Row{row}, err
}
