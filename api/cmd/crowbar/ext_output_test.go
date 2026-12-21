package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

type exitCase struct {
	name string
	err  error
	want int
}

func TestExitCodeOf(t *testing.T) {
	tests := []exitCase{
		{"a usage error", usage(errors.New("bad flag")), 2},
		{"an unreachable engine", errors.Join(errors.New("ctx"), errUnreachable), 19},
		{"a refusal from the engine", errors.New("downgrade refused: 1.0.0 is below installed 2.0.0"), 12},
		{"anything else", errors.New("boom"), 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c exitCase) check(t *testing.T) {
	assert.Equal(t, c.want, exitCodeOf(c.err))
}

func TestEmitters(t *testing.T) {
	var asText, asJSON bytes.Buffer

	require.NoError(t, textEmitter(local.Local{}).record(&asText, summary("quill", "1.0.0", "off")))
	require.NoError(t, jsonEmitter().record(&asJSON, summary("quill", "1.0.0", "off")))

	assert.Equal(t, "quill 1.0.0 off\n", asText.String())
	assert.JSONEq(t, `{"id":"quill","version":"1.0.0","state":"off"}`, asJSON.String())
}
