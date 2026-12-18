package port_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"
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
			var err error = &port.ExitError{Code: tc.code}
			var exit *port.ExitError
			require.ErrorIs(t, err, port.ErrExit)
			require.ErrorAs(t, err, &exit)
			require.Equal(t, tc.code, exit.Code)
			require.Contains(t, err.Error(), "code")
		})
	}
}
