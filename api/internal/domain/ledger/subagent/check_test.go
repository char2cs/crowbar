package subagent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name  string
		scope string
		body  subagent.Body
		ok    bool
	}{
		{"a start named by its spawn tool", "", subagent.Body{Phase: subagent.Start, SpawnToolID: "t1"}, true},
		{"a start named by its scope", "A", subagent.Body{Phase: subagent.Start}, true},
		{"a start named by nothing", "", subagent.Body{Phase: subagent.Start}, false},
		{"an unknown phase", "A", subagent.Body{Phase: "wander"}, false},
		{"a bound with scope and spawn tool", "A", subagent.Body{Phase: subagent.Bound, SpawnToolID: "t1"}, true},
		{"a bound without its scope", "", subagent.Body{Phase: subagent.Bound, SpawnToolID: "t1"}, false},
		{"a bound without its spawn tool", "A", subagent.Body{Phase: subagent.Bound}, false},
		{"a resume in a scope", "A", subagent.Body{Phase: subagent.Resume}, true},
		{"a resume without a scope", "", subagent.Body{Phase: subagent.Resume, SpawnToolID: "t1"}, false},
		{"a stop by its spawn tool", "", subagent.Body{Phase: subagent.Stop, SpawnToolID: "t1"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(row.KindSubagent, "T1", tc.scope, tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, subagent.Check(entry) == nil)
		})
	}
}
