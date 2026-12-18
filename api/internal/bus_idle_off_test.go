//go:build !testhooks

package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBindBusIdle_NeverBindsWithoutTestHooks(t *testing.T) {
	var bound bool
	binder := func(_ BusIdle) { bound = true }

	assert.NotPanics(t, func() { bindBusIdle(binder, nil) })
	assert.NotPanics(t, func() { bindBusIdle(nil, nil) })
	assert.False(t, bound)
}
