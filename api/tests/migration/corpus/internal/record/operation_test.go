package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestOperationRowsIncludeFailedOnesWithTheirError(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	view := probe.StateFile(home, "view.db")
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"failed rows with an error", "SELECT COUNT(*) FROM operations WHERE state = 'failed' AND dismissed = 0 AND error IS NOT NULL AND error <> 'null'", counts.FailedOperations},
		{"other rows", "SELECT COUNT(*) FROM operations WHERE state <> 'failed'", counts.DroppedOperations},
		{"rows with items", "SELECT COUNT(*) FROM operations WHERE items <> '[]'", counts.FailedOperations + counts.DroppedOperations},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, view, tc.query))
		})
	}
}
