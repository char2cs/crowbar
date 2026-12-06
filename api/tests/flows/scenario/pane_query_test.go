package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestPaneQueryValidate(t *testing.T) {
	tests := []struct {
		name    string
		query   scenario.PaneQuery
		wantErr error
	}{
		{name: "label", query: scenario.PaneQuery{Label: "Chat"}},
		{name: "no label", query: scenario.PaneQuery{Expect: "x"}, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.query.Validate(), tc.wantErr)
		})
	}
}
