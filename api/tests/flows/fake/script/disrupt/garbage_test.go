package disrupt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"

	"github.com/stretchr/testify/require"
)

func TestGarbageValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "raw", action: disrupt.Garbage{Event: "tool_post", Raw: "{oops"}},
		{name: "no event", action: disrupt.Garbage{Raw: "x"}, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
