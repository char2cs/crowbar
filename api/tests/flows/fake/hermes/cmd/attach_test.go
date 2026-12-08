package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunAttachLaunchesOneGatewayAndReusesIt(t *testing.T) {
	home := t.TempDir()
	script := scriptFile(t, textScript)
	t.Setenv("CROWBAR_FAKE_SCRIPT", script)
	env := func(out *bytes.Buffer) Environment {
		return Environment{
			Args:       []string{"gateway", "attach", "--json", "--recover"},
			Lookup:     environ(map[string]string{"CROWBAR_FAKE_SCRIPT": script, "HOME": home}).Lookup,
			Stdout:     out,
			Exit:       func(int) {},
			Executable: os.Args[0],
		}
	}
	var first, second bytes.Buffer
	require.Equal(t, 0, Run(context.Background(), env(&first)))
	var state gatewayState
	data, err := os.ReadFile(filepath.Join(home, stateFileName))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &state))
	t.Cleanup(func() { require.NoError(t, syscall.Kill(state.PID, syscall.SIGKILL)) })
	require.Equal(t, 0, Run(context.Background(), env(&second)))
	require.Equal(t, urlOf(t, first.Bytes()), urlOf(t, second.Bytes()))
	require.Contains(t, urlOf(t, first.Bytes()), "ws://127.0.0.1:")
}

func TestRunAttachRefusesAnUnrunnableGateway(t *testing.T) {
	got := Run(context.Background(), Environment{
		Args:       []string{"gateway", "attach"},
		Lookup:     environ(map[string]string{"HOME": t.TempDir()}).Lookup,
		Stdout:     &bytes.Buffer{},
		Exit:       func(int) {},
		Executable: "/nonexistent/hermes",
	})
	require.Equal(t, 2, got)
}
