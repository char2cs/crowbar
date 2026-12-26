package flowset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLifecycle_CloseBeforeStartIsSafe(t *testing.T) {
	flows := newFlows(t)

	assert.NotPanics(t, func() { flows.Lifecycle.Close(t.Context()) })
}
