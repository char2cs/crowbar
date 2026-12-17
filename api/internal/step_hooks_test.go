package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenHooks_ListensOnLoopback(
	t *testing.T,
	built layers,
) {

	assert.Contains(t, built.hooks.URL(), "http://127.0.0.1:")
}
