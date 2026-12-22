package plan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		op   string
		ok   bool
	}{
		{"a replace", plan.Replace, true},
		{"an upsert", plan.Upsert, true},
		{"an unknown operation", "merge", false},
		{"no operation", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(row.KindPlan, "T1", "", plan.Plan{Op: tc.op})
			require.NoError(t, err)
			assert.Equal(t, tc.ok, plan.Check(entry) == nil)
		})
	}
}
