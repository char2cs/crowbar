//go:build !testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatsOptions_ExposeNothingWithoutTheTag(
	t *testing.T,
) {
	assert.Nil(t, newHookStats())
	assert.Empty(t, statsOptions(newHookStats()))
}
