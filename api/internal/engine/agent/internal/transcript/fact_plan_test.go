package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/plan"
)

func TestMap_APlanIsRestatedWhole(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")

	rows, _ := c.mapped(canonical.Event{
		Kind: hook.PlanUpdate,
		Plan: []plan.Step{{Text: "read", Status: "done"}},
	}, hooksSource())

	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.Plan{Op: ledger.PlanReplace, Items: []ledger.PlanItem{{Text: "read", Status: "done"}}},
		bodyOf[ledger.Plan](t, rows[0]))
}

func TestMap_APlanStepIsAnUpsertInItsScope(
	t *testing.T,
) {
	c := liveChatRows(t)
	turnID := c.typed("go")

	rows, _ := c.mapped(canonical.Event{
		Kind: hook.PlanStep, Step: &plan.StepEvent{StepID: "1", Text: "read", Status: "active"},
	}, hooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.Plan{Op: ledger.PlanUpsert, Items: []ledger.PlanItem{{ID: "1", Text: "read", Status: "active"}}},
		bodyOf[ledger.Plan](t, rows[0]))
	none, _ := c.mapped(canonical.Event{Kind: hook.PlanStep, Step: &plan.StepEvent{}}, hooksSource())
	assert.Empty(t, none, "a step names its id")
}
