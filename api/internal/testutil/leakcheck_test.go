package testutil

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
		marked   bool
		wantLeft func(pid int) []string
	}{
		{name: "a process started with the marker is reported", marked: true, wantLeft: func(pid int) []string { return []string{strconv.Itoa(pid)} }},
		{name: "no marked process means nothing is reported", marked: false, wantLeft: func(int) []string { return []string{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(context.Background(), "sleep", "30")
			cmd.Env = os.Environ()
			if tt.marked {
				cmd.Env = append(cmd.Env, entry)
			}
			require.NoError(t, cmd.Start())
			t.Cleanup(func() {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			})
			left, err := survivors(entry)
			require.NoError(t, err)
			require.ElementsMatch(t, tt.wantLeft(cmd.Process.Pid), left)
		})
	}
}
