package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestFold_PlanUpsertAndReplace(t *testing.T) {
	var items []transcript.PlanItem
	items = transcript.FoldPlan(items, transcript.Plan{Op: transcript.PlanUpsert, Items: []transcript.PlanItem{{ID: "1", Text: "read", Status: "pending"}}})
	items = transcript.FoldPlan(items, transcript.Plan{Op: transcript.PlanUpsert, Items: []transcript.PlanItem{{ID: "2", Text: "write", Status: "pending"}}})
	items = transcript.FoldPlan(items, transcript.Plan{Op: transcript.PlanUpsert, Items: []transcript.PlanItem{{ID: "1", Status: "active"}}})

	assert.Equal(t, []transcript.PlanItem{
		{ID: "1", Text: "read", Status: "active"}, {ID: "2", Text: "write", Status: "pending"},
	}, items, "an upsert changes what it names, keeping what it leaves out")
	renamed := transcript.FoldPlan(items, transcript.Plan{Op: transcript.PlanUpsert, Items: []transcript.PlanItem{{ID: "1", Text: "read it"}}})
	assert.Equal(t, transcript.PlanItem{ID: "1", Text: "read it", Status: "active"}, renamed[0], "a rename keeps the step's status")

	items = transcript.FoldPlan(items, transcript.Plan{Op: transcript.PlanUpsert, Items: []transcript.PlanItem{{ID: "2", Status: transcript.PlanStepRemoved}}})
	assert.Equal(t, []transcript.PlanItem{{ID: "1", Text: "read", Status: "active"}}, items, "a removed step leaves the plan")

	items = transcript.FoldPlan(items, transcript.Plan{Op: transcript.PlanReplace, Items: []transcript.PlanItem{{Text: "all new"}}})
	assert.Equal(t, []transcript.PlanItem{{Text: "all new"}}, items, "a replace is the whole plan")
}

func TestState_KeepsTheMainAgentsPlan(t *testing.T) {
	step := func(
		turnID,
		id,
		status string,
	) transcript.Row {
		return row(t, transcript.KindPlan, turnID, transcript.Plan{Op: transcript.PlanUpsert, Items: []transcript.PlanItem{{ID: id, Text: id, Status: status}}})
	}
	st := transcript.Fold("c1", sequenced(t, step("T1", "a", "pending"), step("T1", "b", "pending"), step("T1", "a", "active"),
		scoped(t, transcript.KindPlan, "T1", "A", transcript.Plan{Op: transcript.PlanReplace})))

	assert.Equal(t, []transcript.PlanItem{{ID: "a", Text: "a", Status: "active"}, {ID: "b", Text: "b", Status: "pending"}}, st.Plan(),
		"a subagent's plan is its own")

	next := step("T2", "c", "pending")
	next.Seq = st.Head() + 1
	st.Apply(next)
	assert.Len(t, st.Plan(), 3, "a task list outlives the turn that made it")
	again := row(t, transcript.KindPlan, "T2", transcript.Plan{Op: transcript.PlanReplace, Items: []transcript.PlanItem{{Text: "only"}}})
	again.Seq = st.Head() + 1
	st.Apply(again)
	assert.Equal(t, []transcript.PlanItem{{Text: "only"}}, st.Plan(), "a restatement replaces it whole")
}
