package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func spec(
	t *testing.T,
	path string,
	mode string,
) shell.ProcessSpec {
	t.Helper()
	dir := t.TempDir()
	return shell.ProcessSpec{Path: path, Env: []string{stubEnv + "=" + mode}, Dir: dir, Log: filepath.Join(dir, "shell.log")}
}

func TestProcessWaitSeesAnExit(t *testing.T) {
	process, err := shell.StartProcess(spec(t, "/bin/true", ""))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	require.NoError(t, process.Wait(ctx))
	<-process.Exited()
	require.NoError(t, process.Kill())
}

func TestProcessKillEndsAShellThatIgnoresTheWait(t *testing.T) {
	process, err := shell.StartProcess(spec(t, os.Args[0], stubHang))
	require.NoError(t, err)
	short, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	require.ErrorIs(t, process.Wait(short), context.DeadlineExceeded)
	require.NoError(t, process.Kill())
	<-process.Exited()
}

func TestProcessStartRefusals(t *testing.T) {
	tests := []struct {
		name string
		spec func(t *testing.T) shell.ProcessSpec
	}{
		{
			name: "log directory is missing",
			spec: func(t *testing.T) shell.ProcessSpec {
				t.Helper()
				s := spec(t, "/bin/true", "")
				s.Log = filepath.Join(s.Dir, "absent", "shell.log")
				return s
			},
		},
		{
			name: "binary is missing",
			spec: func(t *testing.T) shell.ProcessSpec {
				t.Helper()
				return spec(t, filepath.Join(t.TempDir(), "missing"), "")
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := shell.StartProcess(tc.spec(t))
			require.Error(t, err)
		})
	}
}
