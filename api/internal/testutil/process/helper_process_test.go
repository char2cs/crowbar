package process

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(HelperMain(m))
}

func runMode(
	t *testing.T,
	mode string,
	payload string,
	stdin string,
) (
	stdout string,
	code int,
) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	cmd.Env = HelperEnv(mode, payload)
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return out.String(), exitErr.ExitCode()
	}
	require.NoError(t, err)
	return out.String(), 0
}

func TestHelperMain(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		payload string
		stdin   string
		want    string
		code    int
	}{
		{name: "stdout echoes the payload", mode: "stdout", payload: "hello", want: "hello"},
		{name: "env prints the payload variable", mode: "env", payload: "value", want: "value"},
		{name: "cat copies stdin", mode: "cat", stdin: "piped", want: "piped"},
		{name: "exit returns the requested code", mode: "exit", payload: "7", code: 7},
		{name: "flood writes the requested chunks", mode: "flood", payload: "2", want: strings.Repeat("x", 2*floodChunk)},
		{name: "stderr leaves stdout empty", mode: "stderr", payload: "oops"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, code := runMode(t, tt.mode, tt.payload, tt.stdin)

			require.Equal(t, tt.want, got)
			require.Equal(t, tt.code, code)
		})
	}
}

func TestHelperEnv(t *testing.T) {
	env := HelperEnv("mode-x", "payload-y")

	require.Contains(t, env, HelperMode+"=mode-x")
	require.Contains(t, env, HelperPayload+"=payload-y")
}
