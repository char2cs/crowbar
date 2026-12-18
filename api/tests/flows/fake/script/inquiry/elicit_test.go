package inquiry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"

	"github.com/stretchr/testify/require"
)

func TestElicitValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "form", action: inquiry.Elicit{Message: "Pick", Mode: "form"}},
		{name: "no message", action: inquiry.Elicit{}, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
