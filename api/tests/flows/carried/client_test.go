package carried_test

import (
	"net/http"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/carried"
	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
)

const (
	sample      = "board"
	exitBundled = 16
)

type world struct {
	spec   engine.Spec
	client carried.Client
}

func openWorld(
	t *testing.T,
	binary daemon.Binary,
) (
	opened *world,
) {
	t.Helper()
	home, err := sandbox.NewHome(t.Context(), flowskit.ShortDir(t), binary.Path)
	require.NoError(t, err)
	spec := engine.Spec{Binary: binary, Home: home, Version: daemon.V1, Timeouts: engine.DefaultTimeouts()}
	running, err := session.OpenSession(t.Context(), spec)
	require.NoError(t, err)
	return &world{spec: spec, client: carried.Client{Session: running}}
}

func (w *world) stop(
	t *testing.T,
) {
	t.Helper()
	_, err := w.client.Session.Reap(t.Context())
	require.NoError(t, err)
}

func (w *world) restart(
	t *testing.T,
	binary daemon.Binary,
) {
	t.Helper()
	w.stop(t)
	w.spec.Binary = binary
	require.NoError(t, w.client.Session.RestartWith(t.Context(), w.spec))
}

func (w *world) extension(
	t *testing.T,
) carried.Extension {
	t.Helper()
	found, err := w.client.Extension(t.Context(), sample)
	require.NoError(t, err)
	return found
}

func (w *world) states(
	t *testing.T,
) []string {
	t.Helper()
	states, err := w.client.States(t.Context(), sample)
	require.NoError(t, err)
	require.NotEmpty(t, states)
	found := []string{}
	for _, state := range states {
		found = append(found, state)
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func requireStatus(
	t *testing.T,
	err error,
	status int,
) {
	t.Helper()
	var refused *session.StatusError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, status, refused.Status)
}

func TestAnExtensionThatIsOffFromTheStart(
	t *testing.T,
) {
	config, err := carried.ConfigFromEnv(os.Getenv)
	if err != nil {
		t.Skipf("tests/flows/run/carried.sh builds the binaries: %v", err)
	}
	w := openWorld(t, config.First)
	defer w.stop(t)

	listed, err := w.client.Listed(t.Context())
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Equal(t, []string{"git", sample}, []string{listed[0].ID, listed[1].ID})
	assert.True(t, listed[1].Bundled)
	assert.Equal(t, "disabled", listed[1].Desired)
	assert.Equal(t, []string{"needs-approval"}, w.states(t))
	requireStatus(t, w.client.Uninstall(t.Context(), sample), http.StatusForbidden)

	requireStatus(t, w.client.Decide(t.Context(), sample, "enable", "stale"), http.StatusConflict)
	assert.Equal(t, []string{"needs-approval"}, w.states(t))
	require.NoError(t, w.client.Decide(t.Context(), sample, "enable", listed[1].Review))
	assert.Equal(t, "enabled", w.extension(t).Desired)
	assert.Equal(t, []string{"approved"}, w.states(t))
	requireStatus(t, w.client.Uninstall(t.Context(), sample), http.StatusForbidden)

	w.restart(t, config.First)
	assert.Equal(t, "enabled", w.extension(t).Desired)
	assert.Equal(t, []string{"approved"}, w.states(t))

	w.restart(t, config.Update)
	updated := w.extension(t)
	assert.Equal(t, "1.0.1", updated.Version)
	assert.Empty(t, updated.Staged.Version)
	assert.Equal(t, "enabled", updated.Desired)

	w.restart(t, config.Widened)
	w.restart(t, config.Widened)
	waiting := w.extension(t)
	assert.Equal(t, "1.0.1", waiting.Version)
	assert.Equal(t, "1.0.2", waiting.Staged.Version)
	assert.Equal(t, "enabled", waiting.Desired)
	assert.Equal(t, []string{"approved"}, w.states(t))

	require.NoError(t, w.client.Decide(t.Context(), sample, "accept", waiting.Staged.Review))
	w.restart(t, config.Widened)
	accepted := w.extension(t)
	assert.Equal(t, "1.0.2", accepted.Version)
	assert.Empty(t, accepted.Staged.Version)
	assert.True(t, accepted.Bundled)
	assert.Equal(t, []string{"approved"}, w.states(t))

	w.stop(t)
	offline := cli.CLI{Binary: config.Widened.Path, Dir: sandbox.LaunchDir, Env: w.spec.Home.Env(nil)}
	refused, err := offline.Run(t.Context(), "", "ext", "uninstall", sample)
	require.NoError(t, err)
	assert.Equal(t, exitBundled, refused.Exit)
	w.restart(t, config.Widened)
}
