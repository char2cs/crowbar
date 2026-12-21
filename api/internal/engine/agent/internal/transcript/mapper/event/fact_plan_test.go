package event_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_APlanIsRestatedWhole(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookPlanUpdate,
		Plan: []plan.Step{{Text: "read", Status: "done"}},
	}, mapfix.HooksSource())

	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.Plan{Op: ledger.PlanReplace, Items: []ledger.PlanItem{{Text: "read", Status: "done"}}},
		mapfix.BodyOf[ledger.Plan](t, rows[0]))
}

func TestMap_APlanStepIsAnUpsertInItsScope(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	turnID := c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{
		Kind: canonical.HookPlanStep, Step: &plan.StepEvent{StepID: "1", Text: "read", Status: "active"},
	}, mapfix.HooksSource())

	require.Len(t, rows, 1)
	assert.Equal(t, turnID, rows[0].TurnID)
	assert.Equal(t, ledger.Plan{Op: ledger.PlanUpsert, Items: []ledger.PlanItem{{ID: "1", Text: "read", Status: "active"}}},
		mapfix.BodyOf[ledger.Plan](t, rows[0]))
	none, _ := c.Mapped(canonical.Event{Kind: canonical.HookPlanStep, Step: &plan.StepEvent{}}, mapfix.HooksSource())
	assert.Empty(t, none, "a step names its id")
}
