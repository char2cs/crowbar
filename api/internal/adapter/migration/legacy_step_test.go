package migration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestPreOpenStep(t *testing.T) {
	step := preOpenStep(StepChatLedger, chatLedgerStepName, 3, staticPlan(migrate.Plan{}))

	assert.Equal(t, migrate.PreOpen, step.Phase)
	assert.Equal(t, 3, step.From)
	assert.Equal(t, legacyLayout, step.To)
	assert.Equal(t, migrate.ID{Number: StepChatLedger, Name: chatLedgerStepName}, step.ID())
	assert.False(t, step.Recurs)
}

func TestRecurring(t *testing.T) {
	assert.True(t, recurring(migrate.Step{}).Recurs)
}

func TestStaticPlan(t *testing.T) {
	fixed := migrate.Plan{}

	plan, err := staticPlan(fixed)(context.Background(), migrate.Env{})

	require.NoError(t, err)
	assert.Equal(t, fixed, plan)
}
