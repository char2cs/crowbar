package engine_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine"
)

func TestWorkbench_CloseOfAnEmptyWorkbenchDoesNothing(t *testing.T) {
	assert.NotPanics(t, func() { engine.Workbench{}.Close(t.Context()) })
}
