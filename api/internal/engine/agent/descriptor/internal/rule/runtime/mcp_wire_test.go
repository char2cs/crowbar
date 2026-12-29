package runtime_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
)

func TestMCPWire_RejectsWhatCannotBeRendered(t *testing.T) {
	testCases := []struct {
		name    string
		wire    runtimespec.MCPWireSpec
		wantMsg string
	}{
		{"a block without a kind", runtimespec.MCPWireSpec{File: "m.json", Flag: "--f", Transport: "http"}, "mcp_wire.kind"},
		{"unknown kind", runtimespec.MCPWireSpec{Kind: "tarball"}, "mcp_wire.kind"},
		{"json file without a file", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindJSONFile, Flag: "--f", Transport: "http"}, "mcp_wire.file"},
		{"json file without a flag", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindJSONFile, File: "m.json", Transport: "http"}, "mcp_wire.flag"},
		{"json file without a transport", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindJSONFile, File: "m.json", Flag: "--f"}, "mcp_wire.transport"},
		{"flags without a table", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindConfigFlags, Flag: "-c", TokenEnv: "T", ApprovalMode: "a"}, "mcp_wire.table"},
		{"flags without a token env", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindConfigFlags, Flag: "-c", Table: "t", ApprovalMode: "a"}, "mcp_wire.token_env"},
		{"flags without an approval mode", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindConfigFlags, Flag: "-c", Table: "t", TokenEnv: "T"}, "mcp_wire.approval_mode"},
		{"room for no server", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay, MaxServers: new(0)}, "mcp_wire.max_servers"},
		{"too many servers", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay, MaxServers: new(1001)}, "mcp_wire.max_servers"},
		{"a wait of nothing", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay, ToolWaitSec: new(0)}, "mcp_wire.tool_wait_sec"},
		{"a wait below nothing", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay, ToolWaitSec: new(-1)}, "mcp_wire.tool_wait_sec"},
		{"a wait past a day", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay, ToolWaitSec: new(86401)}, "mcp_wire.tool_wait_sec"},
		{"limits without a kind", runtimespec.MCPWireSpec{MaxServers: new(16)}, "mcp_wire.kind"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.MCPWire = tc.wire

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestMCPWire_AcceptsAbsentAndCompleteWires(t *testing.T) {
	testCases := []struct {
		name string
		wire runtimespec.MCPWireSpec
	}{
		{"absent", runtimespec.MCPWireSpec{}},
		{"relay", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay}},
		{"relay with limits", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindRelay, MaxServers: new(1), ToolWaitSec: new(86400)}},
		{"json file", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindJSONFile, File: "m.json", Flag: "--f", Transport: "http"}},
		{"flags", runtimespec.MCPWireSpec{Kind: runtimespec.WireKindConfigFlags, Flag: "-c", Table: "t", TokenEnv: "T", ApprovalMode: "a"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.MCPWire = tc.wire

			require.NoError(t, rule.Apply(d))
		})
	}
}
