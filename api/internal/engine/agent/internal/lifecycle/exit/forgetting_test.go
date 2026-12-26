package exit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
)

type fakeReleases struct {
	released []string
}

func (a *fakeReleases) ReleaseRunner(
	runnerID string,
) {
	a.released = append(a.released, runnerID)
}

func TestExitForgetForget(t *testing.T) {
	injections := &exit.FakeInjections{}
	surfaces := presence.NewSurfaces()
	surfaces.Set("r1", "terminal")
	answers := &fakeReleases{}
	exit.NewForget(injections, surfaces, answers.ReleaseRunner).Forget("r1")
	require.Equal(t, []string{"r1"}, injections.Forgot)
	require.Equal(t, []string{"r1"}, answers.released)
	require.Equal(t, model.SurfaceChat, surfaces.Get("r1"))
}
