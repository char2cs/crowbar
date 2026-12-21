package toolmap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

func BuildTool(
	source payload.Payload[descriptor.Expr],
	specs Specs,
) (tool *modeltool.Event) {
	tool = &modeltool.Event{
		ID:        source.Get("tool_id"),
		Name:      source.Get("tool_name"),
		Kind:      toolKind(source, specs.Kinds),
		Locations: buildLocations(specs.Locations, source),
		Target:    source.Get("tool_target"),
		Input:     source.JSON(source.Fields["tool_input"]),

		Title:       source.Get("tool_title"),
		MCPServer:   source.Get("mcp_server"),
		MCPTool:     source.Get("mcp_tool"),
		ExitCode:    toolExitCode(source),
		Interrupted: toolInterrupted(source),

		EditBefore: source.Get("edit_before"),
		EditAfter:  source.Get("edit_after"),
		Cwd:        source.Get("cwd"),
		Diff:       buildDiffFiles(specs.DiffFiles, source),
		Patch:      buildPatch(specs.Patch, source),

		Result:         source.JSON(source.Fields["tool_result"]),
		Output:         source.Get("tool_output"),
		Error:          source.Get("tool_error"),
		Status:         payload.Mapped(specs.Status, source.Get("tool_status")),
		SpawnsScope:    source.Get("spawns_scope"),
		AddressesScope: source.Get("addresses_scope"),
		SpawnsShell:    source.Get("spawns_shell"),
		StopsShell:     source.Get("stops_shell"),
		ShellKind:      payload.Mapped(specs.ShellKinds, source.Get("shell_kind")),
		ShellRef:       source.Get("shell_ref"),
	}
	tool.DurationMS, _ = source.Int(source.Fields["duration_ms"])
	tool.ShellPersistent, _ = source.Bool(source.Fields["shell_persistent"])
	tool.ShellTimeoutMS, _ = source.Int(source.Fields["shell_timeout_ms"])
	return tool
}

func toolKind(
	source payload.Payload[descriptor.Expr],
	kinds map[string]string,
) string {
	kind := source.Get("tool_kind")
	if resolved, ok := payload.LookupKind(kinds, kind); ok {
		return resolved
	}
	return kind
}

func toolExitCode(source payload.Payload[descriptor.Expr]) *int {
	code, ok := source.Int(source.Fields["exit_code"])
	if !ok {
		return nil
	}
	return &code
}

func toolInterrupted(source payload.Payload[descriptor.Expr]) bool {
	interrupted, _ := source.Bool(source.Fields["interrupted"])
	return interrupted
}
