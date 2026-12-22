package event

import (
	ledgerplan "github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func MapPlan(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	[]modelledger.Row,
	error,
) {
	items := make([]ledgerplan.Item, 0, len(ev.Plan))
	for _, step := range ev.Plan {
		items = append(items, ledgerplan.Item{Text: step.Text, Status: step.Status})
	}
	turnID, _ := ingest.TurnFor(st, src, scope, ev.TurnID)
	row, err := modelledger.NewRow(ledgerrow.KindPlan, turnID, scope, ledgerplan.Plan{Op: ledgerplan.Replace, Items: items})
	return []modelledger.Row{row}, err
}

func MapPlanStep(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	[]modelledger.Row,
	error,
) {
	step := ev.Step
	if step == nil || step.StepID == "" {
		return nil, nil
	}
	turnID, _ := ingest.TurnFor(st, src, scope, ev.TurnID)
	row, err := modelledger.NewRow(ledgerrow.KindPlan, turnID, scope, ledgerplan.Plan{Op: ledgerplan.Upsert, Items: []ledgerplan.Item{{
		ID: step.StepID, Text: step.Text, Detail: step.Detail, Status: step.Status,
	}}})
	return []modelledger.Row{row}, err
}
