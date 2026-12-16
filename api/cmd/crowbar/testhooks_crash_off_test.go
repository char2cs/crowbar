//go:build !testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCrashOptions_ExposeNothingWithoutTheTag(
	t *testing.T,
) {
	assert.Nil(t, newHookCrash())
	assert.Empty(t, crashOptions(newHookCrash()))
}
