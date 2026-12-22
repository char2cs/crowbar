package world

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWorld_ImplsOverridesEveryImportStep(t *testing.T) {
	impls := World{}.Impls(Sessions{})

	for _, number := range []int{14, 15, 16, 17, 18, 19, 20} {
		assert.NotNil(t, impls[number].Apply, number)
	}
}
