//go:build !testhooks

package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBindExpiredLeases_NeverBindsWithoutTestHooks(t *testing.T) {
	var bound bool
	binder := func(_ ExpiredLeases) { bound = true }

	assert.NotPanics(t, func() { bindExpiredLeases(binder, nil, nil) })
	assert.NotPanics(t, func() { bindExpiredLeases(nil, nil, nil) })
	assert.False(t, bound)
}
