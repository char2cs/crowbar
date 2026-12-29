package runtimespec_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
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
  max_servers: 16
  tool_wait_sec: 25
  settings: ["a=b"]
`)

	assert.Equal(t, runtimespec.MCPWireSpec{
		Kind:           runtimespec.WireKindConfigFlags,
		Flag:           "-c",
		Table:          "servers",
		TokenEnv:       "PROBE_TOKEN",
		ApprovalMode:   "approve",
		ToolTimeoutSec: 30,
		MaxServers:     new(16),
		ToolWaitSec:    new(25),
		Settings:       []string{"a=b"},
	}, descriptor.MCPWire)
}

func TestMCPWireSpec_AbsentBlockDecodesToNothing(t *testing.T) {
	assert.Equal(t, runtimespec.MCPWireSpec{}, decodeDescriptor(t, "id: probe\n").MCPWire)
}

func TestMCPWireSpec_Limits(t *testing.T) {
	limited := runtimespec.MCPWireSpec{MaxServers: new(16), ToolWaitSec: new(25)}

	assert.Equal(t, 16, limited.ServerLimit())
	assert.Equal(t, 25*time.Second, limited.ToolWait())
	assert.Zero(t, runtimespec.MCPWireSpec{}.ServerLimit())
	assert.Zero(t, runtimespec.MCPWireSpec{}.ToolWait())
}

func TestKnownWireKind(t *testing.T) {
	testCases := []struct {
		kind string
		want bool
	}{
		{runtimespec.WireKindJSONFile, true},
		{runtimespec.WireKindConfigFlags, true},
		{runtimespec.WireKindRelay, true},
		{"", false},
		{"other", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.kind, func(t *testing.T) {
			assert.Equal(t, testCase.want, runtimespec.KnownWireKind(testCase.kind))
			assert.Equal(t, testCase.want, runtimespec.MCPWireSpec{Kind: testCase.kind}.Supported())
		})
	}
}

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}
