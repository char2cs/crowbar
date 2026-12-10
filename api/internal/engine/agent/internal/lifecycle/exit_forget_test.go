package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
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
	injections := &fakeInjections{}
	surfaces := thread.NewLiveSurfaces()
	surfaces.Set("r1", "terminal")
	answers := &fakeReleases{}
	lifecycle.NewExitForget(injections, surfaces, answers).Forget("r1")
	require.Equal(t, []string{"r1"}, injections.forgot)
	require.Equal(t, []string{"r1"}, answers.released)
	require.Equal(t, thread.SurfaceChat, surfaces.Get("r1"))
}
