package storm_test

import (
	"context"
	"net/http"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
)

func TestRigAnswersHealthAndSurvivesAKill(t *testing.T) {
	rig := double.StartRig(t, storm.Config{})
	ctx, cancel := context.WithTimeout(context.Background(), double.BootDeadline)
	defer cancel()
	health, err := rig.Resolve(daemon.V1, "health.get", nil)
	require.NoError(t, err)

	answer, err := rig.Do(ctx, health)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, answer.Status)

	require.NoError(t, rig.Kill(ctx))
	require.NoError(t, rig.Healthy(ctx))
	answer, err = rig.Do(ctx, health)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, answer.Status)
}

func TestRigPinsTheLoginPathToTheConfiguredPath(t *testing.T) {
	for _, path := range []string{
		"/storm/shims:/usr/bin",
		"/storm/$HOME/shims:/usr/bin",
		"/storm/`id`/shims:/usr/bin",
		"/storm/it's/shims:/usr/bin",
		"/storm/$x`y`'z:/usr/bin",
	} {
		t.Run(path, func(t *testing.T) {
			rig := double.StartRig(t, storm.Config{Path: path})
			profile := filepath.Join(rig.Home(), ".profile")

			printed, err := exec.CommandContext(t.Context(), "sh", "-c", `. "$1" && printf %s "$PATH"`, "sh", profile).Output()

			require.NoError(t, err)
			require.Equal(t, path, string(printed))
		})
	}
}
