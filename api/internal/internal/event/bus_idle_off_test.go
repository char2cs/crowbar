//go:build !testhooks

package event

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestBindBusIdle_NeverBindsWithoutTestHooks(t *testing.T) {
	var bound bool
	binder := func(
		_ option.BusIdle,
		_ option.BusIdle,
	) {
		bound = true
	}

	assert.NotPanics(t, func() { bindBusIdle(binder, nil) })
	assert.NotPanics(t, func() { bindBusIdle(nil, nil) })
	assert.False(t, bound)
}
