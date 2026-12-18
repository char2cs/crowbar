package toolcall_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"

	"github.com/stretchr/testify/require"
)

func TestToolValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "named", action: toolcall.Tool{Name: "Read"}},
		{name: "no name", action: toolcall.Tool{}, wantErr: contract.ErrMissingField},
		{name: "bad ask", action: toolcall.Tool{Name: "Edit", Ask: &inquiry.Ask{Parallel: -1}}, wantErr: contract.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
