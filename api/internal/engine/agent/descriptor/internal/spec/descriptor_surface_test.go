package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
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
		{surface.Chat, true},
		{surface.Terminal, false},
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
		want    wire.Channel
	}{
		{surface.Chat, wire.ChannelAPI},
		{surface.Terminal, wire.ChannelHooks},
		{"undeclared", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.surface, func(t *testing.T) {
			assert.Equal(t, testCase.want, descriptor.SurfaceChannel(testCase.surface))
		})
	}
}
