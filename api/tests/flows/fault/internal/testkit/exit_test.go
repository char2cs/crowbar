package testkit_test

import (
	"os/exec"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestExitHelpers(t *testing.T) {
	tests := []struct {
		name     string
		exit     func(t *testing.T) error
		wantCode int
	}{
		{name: "plain exit", exit: testkit.PlainExit, wantCode: 3},
		{name: "sigkill exit", exit: testkit.SigkillExit, wantCode: -1},
		{name: "scripted exit", exit: func(t *testing.T) error { return testkit.ExitOf(t, "exit 5") }, wantCode: 5},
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
	require.NoError(t, testkit.NoError(t))
}
