package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenWasm_BuildsTheRuntime(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.wasm)
}
