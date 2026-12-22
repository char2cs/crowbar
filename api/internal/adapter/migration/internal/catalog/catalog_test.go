package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestSteps_AreNumberedInOrderAndChainLayouts(t *testing.T) {
	steps := catalog.Steps(nil, nil, nil, nil)

	seen := map[int]bool{}
	for _, s := range steps {
		assert.False(t, seen[s.Number], s.Name)
		seen[s.Number] = true
	}
	assert.Equal(t, 0, steps[0].From)
	assert.Equal(t, migratestep.PreOpen, steps[0].Phase)
	last := steps[len(steps)-1]
	assert.Equal(t, "layout", last.Name)
	assert.Equal(t, migratestep.PreOpen, last.Phase)
}
