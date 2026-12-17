//go:build !testhooks

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLeaseOptions_ExposeNothingWithoutTheTag(
	t *testing.T,
) {
	assert.Nil(t, newHookLeases())
	assert.Empty(t, leaseOptions(newHookLeases()))
}
