package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	echoScript    = "steps:\n  - do: echo\n    prefix: \"you said: \"\n"
	initializeRPC = "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{}}\n"
)

func scriptFile(
	t *testing.T,
	body string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script.yaml")
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

type environ map[string]string

func (e environ) Lookup(
	name string,
) (
	value string,
	found bool,
) {
	value, found = e[name]
	return value, found
}

func TestRun(t *testing.T) {
	good := scriptFile(t, echoScript)
	tests := []struct {
		name       string
		args       []string
		env        map[string]string
		stdin      string
		want       int
		wantOutput string
	}{
		{name: "serves and exits clean once stdin closes", args: []string{"app-server"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}, stdin: initializeRPC, want: 0, wantOutput: "\"id\":1"},
		{name: "refuses another verb", args: []string{"exec"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}, want: 2},
		{name: "refuses no verb", env: map[string]string{"CROWBAR_FAKE_SCRIPT": good}, want: 2},
		{name: "refuses a missing script", args: []string{"app-server"}, want: 2},
		{name: "refuses an unreadable script", args: []string{"app-server"}, env: map[string]string{"CROWBAR_FAKE_SCRIPT": good + ".gone"}, want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			got := Run(context.Background(), Environment{
				Args:   tc.args,
				Lookup: environ(tc.env).Lookup,
				Stdin:  strings.NewReader(tc.stdin),
				Stdout: &out,
			})
			require.Equal(t, tc.want, got)
			require.Contains(t, out.String(), tc.wantOutput)
		})
	}
}

func TestRunResumeHoldsTheNativeViewUntilTerminated(t *testing.T) {
	ctx, terminate := context.WithCancel(context.Background())
	exited := make(chan int)
	go func() {
		exited <- Run(ctx, Environment{Args: []string{"resume", "S1"}, Lookup: environ{}.Lookup, Stdin: strings.NewReader("")})
	}()

	terminate()

	require.Equal(t, 0, <-exited)
}
