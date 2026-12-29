package runtime

import (
	"reflect"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
)

func CheckMCPWire(d *spec.Descriptor) error {
	wire := d.MCPWire
	if reflect.ValueOf(wire).IsZero() {
		return nil
	}
	if wire.Kind == "" {
		return text.Invalid(d.ID, "mcp_wire.kind is required: json_file, config_flags or relay")
	}
	if !runtimespec.KnownWireKind(wire.Kind) {
		return text.Invalid(d.ID, "mcp_wire.kind %q is not json_file, config_flags or relay", wire.Kind)
	}
	if missing := missingWireField(wire); missing != "" {
		return text.Invalid(d.ID, "mcp_wire.%s is required for kind %s", missing, wire.Kind)
	}
	return checkWireLimits(d.ID, wire)
}

func checkWireLimits(
	id string,
	wire runtimespec.MCPWireSpec,
) error {
	bounds := []struct {
		name  string
		value *int
		max   int
	}{
		{"max_servers", wire.MaxServers, runtimespec.MaxWireServers},
		{"tool_wait_sec", wire.ToolWaitSec, runtimespec.MaxWireToolWaitSec},
	}
	for _, b := range bounds {
		outside := b.value != nil && *b.value != min(max(*b.value, 1), b.max)
		if outside {
			return text.Invalid(id, "mcp_wire.%s must be between 1 and %d", b.name, b.max)
		}
	}
	return nil
}

func missingWireField(wire runtimespec.MCPWireSpec) string {
	switch wire.Kind {
	case runtimespec.WireKindJSONFile:
		return firstBlank(
			"file", wire.File,
			"flag", wire.Flag,
			"transport", wire.Transport,
		)
	case runtimespec.WireKindConfigFlags:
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
