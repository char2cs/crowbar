package catalog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestPreOpenStep(t *testing.T) {
	step := PreOpen(ChatLedger, ChatLedgerName, 3, Static(migratechange.Plan{}))

	assert.Equal(t, migratestep.PreOpen, step.Phase)
	assert.Equal(t, 3, step.From)
	assert.Equal(t, LegacyLayout, step.To)
	assert.Equal(t, migratestep.ID{Number: ChatLedger, Name: ChatLedgerName}, step.ID())
	assert.False(t, step.Recurs)
}

func TestRecurring(t *testing.T) {
	assert.True(t, Recurring(migratestep.Step{}).Recurs)
}

func TestStaticPlan(t *testing.T) {
	fixed := migratechange.Plan{}

	plan, err := Static(fixed)(context.Background(), migratestep.Env{})

	require.NoError(t, err)
	assert.Equal(t, fixed, plan)
}
