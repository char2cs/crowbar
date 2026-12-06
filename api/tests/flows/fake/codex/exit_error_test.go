package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
)

func TestExitError(t *testing.T) {
	tests := []struct {
		name string
		code int
	}{
		{name: "failure", code: 1},
		{name: "signal style", code: 143},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var err error = &codex.ExitError{Code: tc.code}
			var exit *codex.ExitError
			require.ErrorIs(t, err, codex.ErrExit)
			require.ErrorAs(t, err, &exit)
			require.Equal(t, tc.code, exit.Code)
			require.Contains(t, err.Error(), "code")
		})
	}
}
