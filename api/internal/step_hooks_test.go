package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenHooks_ListensOnLoopback(t *testing.T) {
	built := fullLayers(t)

	assert.Contains(t, built.hooks.URL(), "http://127.0.0.1:")
}
