package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/client/cli"

	"github.com/stretchr/testify/require"
)

const scriptMode = 0o700

func writeScript(
	t *testing.T,
	body string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-crowbar")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body), scriptMode))
	return path
}

func TestCLI_Run(t *testing.T) {
	tests := []struct {
		name   string
		script string
		stdin  string
		want   cli.CLIResult
	}{
		{name: "stdin reaches the process", script: "cat", stdin: "piped", want: cli.CLIResult{Stdout: "piped"}},
		{name: "stdout and exit zero", script: "echo \"$HOME $1\"", want: cli.CLIResult{Stdout: "/h arg\n"}},
		{name: "non-zero exit is a result", script: "echo oops >&2\nexit 3", want: cli.CLIResult{Stderr: "oops\n", Exit: 3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			command := cli.CLI{Binary: writeScript(t, tc.script), Dir: t.TempDir(), Env: []string{"HOME=/h"}}
			got, err := command.Run(context.Background(), tc.stdin, "arg")
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestCLI_Run_KillsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := cli.CLI{Binary: writeScript(t, "while :; do :; done")}.Run(ctx, "")
	require.ErrorIs(t, err, context.Canceled)
}

func TestCLI_Run_MissingBinary(t *testing.T) {
	_, err := cli.CLI{Binary: filepath.Join(t.TempDir(), "absent")}.Run(context.Background(), "")
	require.Error(t, err)
}
