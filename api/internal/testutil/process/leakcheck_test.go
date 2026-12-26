package process

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSurvivorsReportsOnlyProcessesCarryingTheMarker(t *testing.T) {
	const entry = leakRunEnv + "=survivors-test-marker"
	tests := []struct {
		name     string
		env      []string
		wantLeft func(pid int) []string
	}{
		{name: "a process started with the marker is reported", env: []string{entry}, wantLeft: func(pid int) []string { return []string{strconv.Itoa(pid)} }},
		{name: "no marked process means nothing is reported", wantLeft: func(int) []string { return []string{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pid := startMarked(t, tt.env)

			left, err := survivors(entry)
			require.NoError(t, err)
			require.ElementsMatch(t, tt.wantLeft(pid), left)
		})
	}
}

func startMarked(
	t *testing.T,
	env []string,
) (
	pid int,
) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), os.Args[0])
	cmd.Env = append(HelperEnv("block", ""), env...)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return cmd.Process.Pid
}
