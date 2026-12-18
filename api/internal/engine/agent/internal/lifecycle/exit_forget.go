package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
)

type ExitForget struct {
	injections SpawnInjections
	surfaces   *surface.Surfaces
	answers    RunnerAnswerReleaser
}

func NewExitForget(
	injections SpawnInjections,
	surfaces *surface.Surfaces,
	answers RunnerAnswerReleaser,
) *ExitForget {
	return &ExitForget{injections: injections, surfaces: surfaces, answers: answers}
}

func (f *ExitForget) Forget(
	runnerID string,
) {
	f.injections.Forget(runnerID)
	f.surfaces.Drop(runnerID)
	f.answers.ReleaseRunner(runnerID)
}
