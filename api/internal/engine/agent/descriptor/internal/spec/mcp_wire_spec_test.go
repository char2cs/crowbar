package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestMCPWireSpec_DecodesFromADescriptorBlock(t *testing.T) {
	descriptor := decodeDescriptor(t, `
id: probe
mcp_wire:
  kind: config_flags
  flag: "-c"
  table: servers
  token_env: PROBE_TOKEN
  approval_mode: approve
  tool_timeout_sec: 30
  settings: ["a=b"]
`)

	assert.Equal(t, spec.MCPWireSpec{
		Kind:           spec.WireKindConfigFlags,
		Flag:           "-c",
		Table:          "servers",
		TokenEnv:       "PROBE_TOKEN",
		ApprovalMode:   "approve",
		ToolTimeoutSec: 30,
		Settings:       []string{"a=b"},
	}, descriptor.MCPWire)
}

func TestMCPWireSpec_AbsentBlockDecodesToNothing(t *testing.T) {
	assert.Equal(t, spec.MCPWireSpec{}, decodeDescriptor(t, "id: probe\n").MCPWire)
}

func TestKnownWireKind(t *testing.T) {
	testCases := []struct {
		kind string
		want bool
	}{
		{spec.WireKindJSONFile, true},
		{spec.WireKindConfigFlags, true},
		{spec.WireKindRelay, true},
		{"", false},
		{"other", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.kind, func(t *testing.T) {
			assert.Equal(t, testCase.want, spec.KnownWireKind(testCase.kind))
		})
	}
}
