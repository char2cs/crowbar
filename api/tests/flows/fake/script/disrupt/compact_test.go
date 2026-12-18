package disrupt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"

	"github.com/stretchr/testify/require"
)

func TestCompactValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "manual", action: disrupt.Compact{Trigger: "manual", MS: 800}},
		{name: "negative", action: disrupt.Compact{MS: -1}, wantErr: contract.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
