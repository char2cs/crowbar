package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestMCPWire_RejectsWhatCannotBeRendered(t *testing.T) {
	testCases := []struct {
		name    string
		wire    spec.MCPWireSpec
		wantMsg string
	}{
		{"unknown kind", spec.MCPWireSpec{Kind: "tarball"}, "mcp_wire.kind"},
		{"json file without a file", spec.MCPWireSpec{Kind: spec.WireKindJSONFile, Flag: "--f", Transport: "http"}, "mcp_wire.file"},
		{"json file without a flag", spec.MCPWireSpec{Kind: spec.WireKindJSONFile, File: "m.json", Transport: "http"}, "mcp_wire.flag"},
		{"json file without a transport", spec.MCPWireSpec{Kind: spec.WireKindJSONFile, File: "m.json", Flag: "--f"}, "mcp_wire.transport"},
		{"flags without a table", spec.MCPWireSpec{Kind: spec.WireKindConfigFlags, Flag: "-c", TokenEnv: "T", ApprovalMode: "a"}, "mcp_wire.table"},
		{"flags without a token env", spec.MCPWireSpec{Kind: spec.WireKindConfigFlags, Flag: "-c", Table: "t", ApprovalMode: "a"}, "mcp_wire.token_env"},
		{"flags without an approval mode", spec.MCPWireSpec{Kind: spec.WireKindConfigFlags, Flag: "-c", Table: "t", TokenEnv: "T"}, "mcp_wire.approval_mode"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.MCPWire = tc.wire

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestMCPWire_AcceptsAbsentAndCompleteWires(t *testing.T) {
	testCases := []struct {
		name string
		wire spec.MCPWireSpec
	}{
		{"absent", spec.MCPWireSpec{}},
		{"relay", spec.MCPWireSpec{Kind: spec.WireKindRelay}},
		{"json file", spec.MCPWireSpec{Kind: spec.WireKindJSONFile, File: "m.json", Flag: "--f", Transport: "http"}},
		{"flags", spec.MCPWireSpec{Kind: spec.WireKindConfigFlags, Flag: "-c", Table: "t", TokenEnv: "T", ApprovalMode: "a"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.MCPWire = tc.wire

			require.NoError(t, rule.Apply(d))
		})
	}
}
