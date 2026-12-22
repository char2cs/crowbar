package plan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerplan "github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func planRow(
	t *testing.T,
	scope string,
	body ledgerplan.Plan,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindPlan, "T1", scope, body)
	require.NoError(t, err)
	return r
}

func step(
	t *testing.T,
	id,
	status string,
) ledgerrow.Row {
	t.Helper()
	return planRow(t, "", ledgerplan.Plan{Op: ledgerplan.Upsert, Items: []ledgerplan.Item{{ID: id, Text: id, Status: status}}})
}

func TestPlanFold_KeepsTheMainAgentsPlan(t *testing.T) {
	var f ledgerplan.Book
	for _, r := range []ledgerrow.Row{
		step(t, "a", "pending"), step(t, "b", "pending"), step(t, "a", "active"),
		planRow(t, "A", ledgerplan.Plan{Op: ledgerplan.Replace}),
	} {
		f.Apply(r)
	}

	assert.Equal(t, []ledgerplan.Item{{ID: "a", Text: "a", Status: "active"}, {ID: "b", Text: "b", Status: "pending"}}, f.Items(),
		"a subagent's plan is its own")

	f.Apply(step(t, "c", "pending"))
	assert.Len(t, f.Items(), 3, "a task list outlives the turn that made it")
	f.Apply(planRow(t, "", ledgerplan.Plan{Op: ledgerplan.Replace, Items: []ledgerplan.Item{{Text: "only"}}}))
	assert.Equal(t, []ledgerplan.Item{{Text: "only"}}, f.Items(), "a restatement replaces it whole")
}

func TestPlanFold_CloneIsIndependentOfTheOriginal(t *testing.T) {
	var f ledgerplan.Book
	f.Apply(step(t, "a", "pending"))
	clone := f.Clone()

	f.Apply(step(t, "b", "pending"))

	assert.Len(t, clone.Items(), 1)
	assert.Len(t, f.Items(), 2)
}

func TestPlanFold_IgnoresUndecodableRows(t *testing.T) {
	var f ledgerplan.Book

	f.Apply(ledgerrow.Row{Kind: ledgerrow.KindPlan, Body: []byte("{")})

	assert.Empty(t, f.Items())
}
