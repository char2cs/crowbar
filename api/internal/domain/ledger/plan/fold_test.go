package plan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
)

func TestFold_UpsertAndReplace(t *testing.T) {
	var items []plan.Item
	items = plan.Fold(items, plan.Plan{Op: plan.Upsert, Items: []plan.Item{{ID: "1", Text: "read", Status: "pending"}}})
	items = plan.Fold(items, plan.Plan{Op: plan.Upsert, Items: []plan.Item{{ID: "2", Text: "write", Status: "pending"}}})
	items = plan.Fold(items, plan.Plan{Op: plan.Upsert, Items: []plan.Item{{ID: "1", Status: "active"}}})

	assert.Equal(t, []plan.Item{
		{ID: "1", Text: "read", Status: "active"}, {ID: "2", Text: "write", Status: "pending"},
	}, items, "an upsert changes what it names, keeping what it leaves out")
	renamed := plan.Fold(items, plan.Plan{Op: plan.Upsert, Items: []plan.Item{{ID: "1", Text: "read it"}}})
	assert.Equal(t, plan.Item{ID: "1", Text: "read it", Status: "active"}, renamed[0], "a rename keeps the step's status")

	items = plan.Fold(items, plan.Plan{Op: plan.Upsert, Items: []plan.Item{{ID: "2", Status: plan.StepRemoved}}})
	assert.Equal(t, []plan.Item{{ID: "1", Text: "read", Status: "active"}}, items, "a removed step leaves the plan")

	items = plan.Fold(items, plan.Plan{Op: plan.Upsert, Items: []plan.Item{{ID: "9", Status: plan.StepRemoved}}})
	assert.Len(t, items, 1, "removing an unknown step changes nothing")

	items = plan.Fold(items, plan.Plan{Op: plan.Replace, Items: []plan.Item{{Text: "all new"}}})
	assert.Equal(t, []plan.Item{{Text: "all new"}}, items, "a replace is the whole plan")
}
