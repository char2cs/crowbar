package disrupt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"

	"github.com/stretchr/testify/require"
)

func TestFailValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "limit", action: disrupt.Fail{Reason: "limit", Kind: "rate_limit"}},
		{name: "empty", action: disrupt.Fail{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
