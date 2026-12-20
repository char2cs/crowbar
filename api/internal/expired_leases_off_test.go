//go:build !testhooks

package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestBindExpiredLeases_NeverBindsWithoutTestHooks(t *testing.T) {
	var bound bool
	binder := func(_ option.ExpiredLeases) { bound = true }

	assert.NotPanics(t, func() { bindExpiredLeases(binder, nil, nil) })
	assert.NotPanics(t, func() { bindExpiredLeases(nil, nil, nil) })
	assert.False(t, bound)
}
