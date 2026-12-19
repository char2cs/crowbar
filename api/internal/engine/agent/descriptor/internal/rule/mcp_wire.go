package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkMCPWire(d *spec.Descriptor) error {
	wire := d.MCPWire
	if wire.Kind == "" {
		return nil
	}
	if !spec.KnownWireKind(wire.Kind) {
		return invalid(d.ID, "mcp_wire.kind %q is not json_file, config_flags or relay", wire.Kind)
	}
	if missing := missingWireField(wire); missing != "" {
		return invalid(d.ID, "mcp_wire.%s is required for kind %s", missing, wire.Kind)
	}
	return nil
}

func missingWireField(wire spec.MCPWireSpec) string {
	switch wire.Kind {
	case spec.WireKindJSONFile:
		return firstBlank(
			"file", wire.File,
			"flag", wire.Flag,
			"transport", wire.Transport,
		)
	case spec.WireKindConfigFlags:
		return firstBlank(
			"flag", wire.Flag,
			"table", wire.Table,
			"token_env", wire.TokenEnv,
			"approval_mode", wire.ApprovalMode,
		)
	}
	return ""
}

func firstBlank(pairs ...string) string {
	for index := 0; index+1 < len(pairs); index += 2 {
		if pairs[index+1] == "" {
			return pairs[index]
		}
	}
	return ""
}
