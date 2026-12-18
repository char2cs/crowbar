package toolmap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/hookdoc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func BuildTool(
	payload hookdoc.InboundHookPayload,
	specs InboundToolSpecs,
) (tool *model.ToolEvent) {
	tool = &model.ToolEvent{
		ID:        payload.Get("tool_id"),
		Name:      payload.Get("tool_name"),
		Kind:      toolKind(payload, specs.Kinds),
		Locations: buildLocations(specs.Locations, payload.Decoded),
		Target:    payload.Get("tool_target"),
		Input:     mapvalue.JSON(payload.Decoded, payload.Fields["tool_input"]),

		Title:       payload.Get("tool_title"),
		MCPServer:   payload.Get("mcp_server"),
		MCPTool:     payload.Get("mcp_tool"),
		ExitCode:    toolExitCode(payload),
		Interrupted: toolInterrupted(payload),

		EditBefore: payload.Get("edit_before"),
		EditAfter:  payload.Get("edit_after"),
		Cwd:        payload.Get("cwd"),
		Diff:       buildDiffFiles(specs.DiffFiles, payload.Decoded),
		Patch:      buildPatch(specs.Patch, payload.Decoded),

		Result:         mapvalue.JSON(payload.Decoded, payload.Fields["tool_result"]),
		Output:         payload.Get("tool_output"),
		Error:          payload.Get("tool_error"),
		Status:         hookdoc.Mapped(specs.Status, payload.Get("tool_status")),
		SpawnsScope:    payload.Get("spawns_scope"),
		AddressesScope: payload.Get("addresses_scope"),
		SpawnsShell:    payload.Get("spawns_shell"),
		StopsShell:     payload.Get("stops_shell"),
		ShellKind:      hookdoc.Mapped(specs.ShellKinds, payload.Get("shell_kind")),
		ShellRef:       payload.Get("shell_ref"),
	}
	tool.DurationMS, _ = mapvalue.Int(payload.Decoded, payload.Fields["duration_ms"])
	tool.ShellPersistent, _ = mapfield.Bool(payload.Decoded, payload.Fields["shell_persistent"])
	tool.ShellTimeoutMS, _ = mapvalue.Int(payload.Decoded, payload.Fields["shell_timeout_ms"])
	return tool
}

func toolKind(
	payload hookdoc.InboundHookPayload,
	kinds map[string]string,
) string {
	kind := payload.Get("tool_kind")
	if resolved, ok := mapfield.LookupKind(kinds, kind); ok {
		return resolved
	}
	return kind
}

func toolExitCode(payload hookdoc.InboundHookPayload) *int {
	code, ok := mapvalue.Int(payload.Decoded, payload.Fields["exit_code"])
	if !ok {
		return nil
	}
	return &code
}

func toolInterrupted(payload hookdoc.InboundHookPayload) bool {
	interrupted, _ := mapfield.Bool(payload.Decoded, payload.Fields["interrupted"])
	return interrupted
}
