package session_test

import (
	"context"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
)

func TestSession_ReapsAKillByTheHook(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		flags []string
	}{
		{name: "exit 137"},
		{name: "sigkill", flags: []string{serving.SigKill}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, testkit.RunPoint(t, point.NewThread, tc.flags...))
		})
	}
}

func TestSession_RefusesADeathTheHookDidNotCause(t *testing.T) {
	t.Parallel()
	err := testkit.RunPoint(t, point.NewThread, serving.Crash)
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, serving.CrashStatus, exit.ExitCode())
}

func TestSession_IsAliveForACallerWhoseContextHasEnded(t *testing.T) {
	t.Parallel()
	config := testkit.Config(t)
	home, err := sandbox.NewHome(t.Context(), flowskit.ShortDir(t), config.Binary.Path)
	require.NoError(t, err)
	open, err := session.OpenSession(t.Context(), engine.Spec{
		Binary:   config.Binary,
		Home:     home,
		Env:      map[string]string{fake.EnvScript: config.BranchOutScript},
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
	})
	require.NoError(t, err)
	ended, end := context.WithCancel(t.Context())
	end()
	assert.True(t, open.Alive(ended))
	require.NoError(t, open.Close(t.Context()))
	assert.False(t, open.Alive(ended))
}

func TestMain(m *testing.M) {
	os.Exit(testkit.Main(m))
}
