package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenWasm_BuildsTheRuntime(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Wasm)
}
