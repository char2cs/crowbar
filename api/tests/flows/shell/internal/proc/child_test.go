package proc_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/proc"
)

func spec(
	t *testing.T,
	path string,
	mode string,
) proc.Spec {
	t.Helper()
	dir := t.TempDir()
	return proc.Spec{Path: path, Env: []string{double.StubEnv + "=" + mode}, Dir: dir, Log: filepath.Join(dir, "shell.log")}
}

func TestProcessWaitSeesAnExit(t *testing.T) {
	process, err := proc.Start(spec(t, testkit.Program(t, "true"), ""))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), double.TestTimeout)
	defer cancel()
	require.NoError(t, process.Wait(ctx))
	<-process.Exited()
	require.NoError(t, process.Kill())
}

func TestProcessKillEndsAShellThatIgnoresTheWait(t *testing.T) {
	process, err := proc.Start(spec(t, os.Args[0], double.StubHang))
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
		spec func(t *testing.T) proc.Spec
	}{
		{
			name: "log directory is missing",
			spec: func(t *testing.T) proc.Spec {
				t.Helper()
				s := spec(t, testkit.Program(t, "true"), "")
				s.Log = filepath.Join(s.Dir, "absent", "shell.log")
				return s
			},
		},
		{
			name: "binary is missing",
			spec: func(t *testing.T) proc.Spec {
				t.Helper()
				return spec(t, filepath.Join(t.TempDir(), "missing"), "")
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := proc.Start(tc.spec(t))
			require.Error(t, err)
		})
	}
}

func TestMain(m *testing.M) {
	double.Dispatch()
	os.Exit(m.Run())
}
