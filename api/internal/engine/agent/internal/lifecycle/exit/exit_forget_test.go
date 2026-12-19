package exit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/abandonfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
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
	injections := &abandonfix.FakeInjections{}
	surfaces := thread.NewLiveSurfaces()
	surfaces.Set("r1", "terminal")
	answers := &fakeReleases{}
	exit.NewForget(injections, surfaces, answers).Forget("r1")
	require.Equal(t, []string{"r1"}, injections.Forgot)
	require.Equal(t, []string{"r1"}, answers.released)
	require.Equal(t, thread.SurfaceChat, surfaces.Get("r1"))
}
