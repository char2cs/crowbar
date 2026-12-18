package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"

	"github.com/stretchr/testify/require"
)

func TestRequireHelpers(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "text present", action: utter.Diff{Text: "+a"}},
		{name: "text missing", action: utter.Diff{}, wantErr: contract.ErrMissingField},
		{name: "count zero", action: disrupt.Sleep{}},
		{name: "count negative", action: disrupt.Sleep{MS: -2}, wantErr: contract.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
