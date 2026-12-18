package legacyworld

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
)

func TestWorld_ImplsOverridesEveryImportStep(t *testing.T) {
	impls := World{}.Impls(Sessions{})

	for _, number := range []int{step.Spaces, step.Folders, step.Threads, step.SplitViewDB, step.ThreadData, step.HandOff, step.Drop} {
		assert.NotNil(t, impls[number].Apply, number)
	}
}
