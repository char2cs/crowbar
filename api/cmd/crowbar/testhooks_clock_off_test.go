//go:build !testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClockOptions_ExposeNothingWithoutTheTag(
	t *testing.T,
) {
	assert.Nil(t, newHookClock())
	assert.Empty(t, clockOptions(newHookClock()))
}
