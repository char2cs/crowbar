package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

func TestStatusErrorSaysWhatAnsweredAndWhatWasWanted(t *testing.T) {
	tests := []struct {
		name string
		err  *ledger.StatusError
		want string
	}{
		{name: "nothing named", err: &ledger.StatusError{Status: 507}, want: "status 507: "},
		{name: "a named status", err: &ledger.StatusError{Status: 200, Wanted: 201}, want: "status 200, want 201: "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.err, ledger.ErrUnexpected)
			require.ErrorContains(t, tc.err, tc.want)
		})
	}
}
