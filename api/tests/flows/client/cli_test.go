package client_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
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
		want   client.CLIResult
	}{
		{name: "stdin reaches the process", script: "cat", stdin: "piped", want: client.CLIResult{Stdout: "piped"}},
		{name: "stdout and exit zero", script: "echo \"$HOME $1\"", want: client.CLIResult{Stdout: "/h arg\n"}},
		{name: "non-zero exit is a result", script: "echo oops >&2\nexit 3", want: client.CLIResult{Stderr: "oops\n", Exit: 3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cli := client.CLI{Binary: writeScript(t, tc.script), Dir: t.TempDir(), Env: []string{"HOME=/h"}}
			got, err := cli.Run(context.Background(), tc.stdin, "arg")
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestCLI_Run_KillsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.CLI{Binary: writeScript(t, "while :; do :; done")}.Run(ctx, "")
	require.ErrorIs(t, err, context.Canceled)
}

func TestCLI_Run_MissingBinary(t *testing.T) {
	_, err := client.CLI{Binary: filepath.Join(t.TempDir(), "absent")}.Run(context.Background(), "")
	require.Error(t, err)
}
