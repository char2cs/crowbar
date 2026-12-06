package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestToolValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "named", action: script.Tool{Name: "Read"}},
		{name: "no name", action: script.Tool{}, wantErr: script.ErrMissingField},
		{name: "bad ask", action: script.Tool{Name: "Edit", Ask: &script.Ask{Parallel: -1}}, wantErr: script.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
