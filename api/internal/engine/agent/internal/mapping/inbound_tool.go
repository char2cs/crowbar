package mapping

import (
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func buildTool(
	payload inboundHookPayload,
	specs inboundToolSpecs,
) (tool *modeltool.Event) {
	tool = &modeltool.Event{
		ID:        payload.get("tool_id"),
		Name:      payload.get("tool_name"),
		Kind:      toolKind(payload, specs.kinds),
		Locations: buildLocations(specs.locations, payload.decoded),
		Target:    payload.get("tool_target"),
		Input:     JSON(payload.decoded, payload.fields["tool_input"]),

		Title:       payload.get("tool_title"),
		MCPServer:   payload.get("mcp_server"),
		MCPTool:     payload.get("mcp_tool"),
		ExitCode:    toolExitCode(payload),
		Interrupted: toolInterrupted(payload),

		EditBefore: payload.get("edit_before"),
		EditAfter:  payload.get("edit_after"),
		Cwd:        payload.get("cwd"),
		Diff:       buildDiffFiles(specs.diffFiles, payload.decoded),
		Patch:      buildPatch(specs.patch, payload.decoded),

		Result:         JSON(payload.decoded, payload.fields["tool_result"]),
		Output:         payload.get("tool_output"),
		Error:          payload.get("tool_error"),
		Status:         mapped(specs.status, payload.get("tool_status")),
		SpawnsScope:    payload.get("spawns_scope"),
		AddressesScope: payload.get("addresses_scope"),
		SpawnsShell:    payload.get("spawns_shell"),
		StopsShell:     payload.get("stops_shell"),
		ShellKind:      mapped(specs.shellKinds, payload.get("shell_kind")),
		ShellRef:       payload.get("shell_ref"),
	}
	tool.DurationMS, _ = Int(payload.decoded, payload.fields["duration_ms"])
	tool.ShellPersistent, _ = Bool(payload.decoded, payload.fields["shell_persistent"])
	tool.ShellTimeoutMS, _ = Int(payload.decoded, payload.fields["shell_timeout_ms"])
	return tool
}

func toolKind(
	payload inboundHookPayload,
	kinds map[string]string,
) string {
	kind := payload.get("tool_kind")
	if resolved, ok := LookupKind(kinds, kind); ok {
		return resolved
	}
	return kind
}

func toolExitCode(payload inboundHookPayload) *int {
	code, ok := Int(payload.decoded, payload.fields["exit_code"])
	if !ok {
		return nil
	}
	return &code
}

func toolInterrupted(payload inboundHookPayload) bool {
	interrupted, _ := Bool(payload.decoded, payload.fields["interrupted"])
	return interrupted
}
