package provider

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
)

func TestEscapedMember(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	source, err := exec.LookPath("sleep")
	require.NoError(t, err)
	body, err := os.ReadFile(source)
	require.NoError(t, err)
	provider := filepath.Join(dir, "claude")
	require.NoError(t, os.WriteFile(provider, body, 0o700))
	cmd := &exec.Cmd{Path: provider, Args: []string{"claude", "600"}, Env: []string{reap.EnvReapTag + "=mine"}}
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	mine := procNUL + reap.EnvReapTag + "=mine" + procNUL
	other := procNUL + reap.EnvReapTag + "=other" + procNUL
	tests := []struct {
		name    string
		pid     int
		marker  string
		allowed string
		want    reap.Member
		ok      bool
	}{
		{name: "tagged provider outside the fakes", pid: cmd.Process.Pid, marker: mine, allowed: "/fakes", want: reap.Member{PID: cmd.Process.Pid, Command: provider}, ok: true},
		{name: "tagged provider among the fakes", pid: cmd.Process.Pid, marker: mine, allowed: dir},
		{name: "provider of another engine", pid: cmd.Process.Pid, marker: other, allowed: "/fakes"},
		{name: "process that is gone", pid: 0, marker: mine, allowed: "/fakes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			member, ok := escapedMember(tc.pid, tc.marker, tc.allowed)

			require.Equal(t, tc.ok, ok)
			require.Equal(t, tc.want, member)
		})
	}
}
