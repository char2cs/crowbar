package wire_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestChannelBlock_AskIsPreferredOverIn(t *testing.T) {
	declaredEvent := event.Spec{
		API: &wire.ChannelBlock{In: wire.Ref{"in-wire"}, Ask: wire.Ref{"ask-wire"}},
	}

	wireRef, direction := declaredEvent.WireEventFor(wire.ChannelAPI)

	assert.Equal(t, wire.Ref{"ask-wire"}, wireRef)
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
	declaredEvent := event.Spec{API: &wire.ChannelBlock{}}

	wired, direction := declaredEvent.WireEventFor(wire.ChannelAPI)

	assert.Empty(t, wired)
	assert.Empty(t, direction)
}

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}
