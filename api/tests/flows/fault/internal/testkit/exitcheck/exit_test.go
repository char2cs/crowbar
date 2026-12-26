package exitcheck_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit/exitcheck"
)

func TestExitHelpers(t *testing.T) {
	tests := []struct {
		name     string
		exit     func(t *testing.T) error
		wantCode int
	}{
		{name: "plain exit", exit: exitcheck.PlainExit, wantCode: 3},
		{name: "sigkill exit", exit: exitcheck.SigkillExit, wantCode: -1},
		{name: "scripted exit", exit: func(t *testing.T) error {
			t.Helper()
			return exitcheck.ExitOf(t, "exit 5")
		}, wantCode: 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var exit *exec.ExitError
			require.ErrorAs(t, tc.exit(t), &exit)
			require.Equal(t, tc.wantCode, exit.ExitCode())
		})
	}
}

func TestNoError(t *testing.T) {
	require.NoError(t, exitcheck.NoError(t))
}
