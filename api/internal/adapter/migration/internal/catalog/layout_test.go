package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestPlanLedgerLayout_RecordsTheLayoutChange(t *testing.T) {
	plan, err := catalog.PlanLedgerLayout(t.Context(), migratestep.Env{})

	require.NoError(t, err)
	assert.Equal(t, []migratechange.Action{{Kind: migratechange.Record, Subject: "LAYOUT 0 -> 1", Count: 1}}, plan.Actions)
}

func TestRecordLayout_WritesNothing(t *testing.T) {
	counts, err := catalog.RecordLayout(t.Context(), migratestep.Env{}, nil)

	require.NoError(t, err)
	assert.Nil(t, counts)
}
