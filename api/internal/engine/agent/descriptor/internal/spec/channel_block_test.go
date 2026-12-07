package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestChannelBlock_AskIsPreferredOverIn(t *testing.T) {
	event := spec.EventSpec{
		API: &spec.ChannelBlock{In: spec.WireRef{"in-wire"}, Ask: spec.WireRef{"ask-wire"}},
	}

	wire, direction := event.WireEventFor(spec.ChannelAPI)

	assert.Equal(t, spec.WireRef{"ask-wire"}, wire)
	assert.Equal(t, "ask", direction)
}

func TestChannelBlock_DeclaresItsOwnFields(t *testing.T) {
	descriptor := decodeDescriptor(t, `
events:
  tool_pre:
    api:
      in: item/started
      unverified: true
      unverified_fields: [tool_id]
      by_wire: { item/started: { tool_id: id } }
`)

	block := descriptor.Events["tool_pre"].API
	require.NotNil(t, block)
	assert.True(t, block.Unverified)
	assert.Equal(t, []string{"tool_id"}, block.UnverifiedFields)
	assert.Equal(t, "id", block.ByWire["item/started"]["tool_id"])
}

func TestChannelBlock_WithoutAWireDeclaresNone(t *testing.T) {
	event := spec.EventSpec{API: &spec.ChannelBlock{}}

	wire, direction := event.WireEventFor(spec.ChannelAPI)

	assert.Empty(t, wire)
	assert.Empty(t, direction)
}
