package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const surfaceDescriptor = `
surfaces:
  chat: { channel: api, start_here: true }
  terminal: { channel: hooks }
`

func TestDescriptor_SurfaceStartHere(t *testing.T) {
	descriptor := decodeDescriptor(t, surfaceDescriptor)
	testCases := []struct {
		surface string
		want    bool
	}{
		{spec.SurfaceChat, true},
		{spec.SurfaceTerminal, false},
		{"undeclared", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.surface, func(t *testing.T) {
			assert.Equal(t, testCase.want, descriptor.SurfaceStartHere(testCase.surface))
		})
	}
}

func TestDescriptor_SurfaceChannel(t *testing.T) {
	descriptor := decodeDescriptor(t, surfaceDescriptor)
	testCases := []struct {
		surface string
		want    spec.Channel
	}{
		{spec.SurfaceChat, spec.ChannelAPI},
		{spec.SurfaceTerminal, spec.ChannelHooks},
		{"undeclared", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.surface, func(t *testing.T) {
			assert.Equal(t, testCase.want, descriptor.SurfaceChannel(testCase.surface))
		})
	}
}
