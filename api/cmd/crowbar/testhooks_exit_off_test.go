//go:build !testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommitOptions_ExposeNothingWithoutTheTag(
	t *testing.T,
) {
	assert.Nil(t, newHookExit())
	assert.Empty(t, commitOptions(newHookExit()))
}
