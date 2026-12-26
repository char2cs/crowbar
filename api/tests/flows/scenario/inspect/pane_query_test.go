package inspect_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestPaneQueryValidate(t *testing.T) {
	tests := []struct {
		name    string
		query   inspect.PaneQuery
		wantErr error
	}{
		{name: "label", query: inspect.PaneQuery{Label: "Chat"}},
		{name: "no label", query: inspect.PaneQuery{Expect: "x"}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.query.Validate(), tc.wantErr)
		})
	}
}
