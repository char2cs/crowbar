package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenWasm_BuildsTheRuntime(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.wasm)
}
