package turn

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

func ToolItem(
	tool *toolcall.Tool,
	id string,
	status string,
) map[string]any {
	switch {
	case tool.Kind == wire.KindMCP || tool.MCPServer != "":
		return mcpItem(tool, id, status)
	case tool.Kind == wire.KindEdit:
		return fileChangeItem(tool, id, status)
	case tool.Kind == wire.KindFetch:
		return map[string]any{"type": wire.ItemWebSearch, "id": id, "query": cmp.Or(tool.Target, tool.Name)}
	case tool.Kind == wire.KindSubagent || tool.Kind == wire.KindMeta:
		return collabItem(tool, id, status)
	}
	return commandItem(tool, id, status)
}

func commandItem(
	tool *toolcall.Tool,
	id string,
	status string,
) (
	item map[string]any,
) {
	command := cmp.Or(tool.Target, tool.Name)
	item = map[string]any{
		"type":             wire.ItemCommand,
		"id":               id,
		"command":          command,
		"status":           status,
		"processId":        NilIfEmpty(cmp.Or(tool.ShellRef, tool.SpawnsShell)),
		"commandActions":   []any{map[string]any{"type": actionOf(tool.Kind), "command": command}},
		"aggregatedOutput": nil,
		"exitCode":         nil,
		"durationMs":       nil,
	}
	if status != wire.StatusInProgress {
		item["aggregatedOutput"] = outputOf(tool)
		item["exitCode"] = exitCodeOf(tool, status)
		item["durationMs"] = tool.MS
	}
	return item
}

func fileChangeItem(
	tool *toolcall.Tool,
	id string,
	status string,
) map[string]any {
	change := map[string]any{
		"path": tool.Target,
		"kind": map[string]any{"type": wire.ChangeUpdate},
		"diff": patchOf(tool),
	}
	return map[string]any{"type": wire.ItemFileChange, "id": id, "changes": []any{change}, "status": status}
}

func mcpItem(
	tool *toolcall.Tool,
	id string,
	status string,
) (
	item map[string]any,
) {
	item = map[string]any{
		"type":       wire.ItemMCPToolCall,
		"id":         id,
		"server":     tool.MCPServer,
		"tool":       cmp.Or(tool.MCPTool, tool.Name),
		"status":     status,
		"arguments":  tool.Input,
		"result":     nil,
		"error":      nil,
		"durationMs": nil,
	}
	if status == wire.StatusCompleted {
		item["result"] = map[string]any{
			"content":           []any{map[string]any{"type": wire.ContentText, "text": tool.Result}},
			"structuredContent": nil,
		}
	}
	if status == wire.StatusFailed {
		item["error"] = map[string]any{"message": cmp.Or(tool.Error, status)}
	}
	if status != wire.StatusInProgress {
		item["durationMs"] = tool.MS
	}
	return item
}

func collabItem(
	tool *toolcall.Tool,
	id string,
	status string,
) map[string]any {
	name, receiver := wire.CollabSpawn, tool.SpawnsScope
	if tool.Kind == wire.KindMeta {
		name, receiver = wire.CollabWait, tool.AddressesScope
	}
	receivers := []any{}
	spawned := status != wire.StatusInProgress
	addressed := tool.Kind == wire.KindMeta
	listed := spawned || addressed
	if receiver != "" && listed {
		receivers = append(receivers, receiver)
	}
	return map[string]any{
		"type":              wire.ItemCollabAgent,
		"id":                id,
		"tool":              name,
		"status":            collabStatus(status),
		"receiverThreadIds": receivers,
		"prompt":            tool.Title,
		"agentsStates":      map[string]any{},
	}
}

func collabStatus(
	status string,
) string {
	if status == wire.StatusDeclined {
		return wire.StatusFailed
	}
	return status
}

func actionOf(
	kind string,
) string {
	switch kind {
	case wire.KindRead:
		return wire.ActionRead
	case wire.KindSearch:
		return wire.ActionSearch
	}
	return wire.ActionUnknown
}

func outputOf(
	tool *toolcall.Tool,
) string {
	if tool.Output != "" {
		return tool.Output
	}
	if tool.OutputLines > 0 {
		return generatedOutput(tool.OutputLines)
	}
	return cmp.Or(tool.Result, tool.Error)
}

func generatedOutput(
	lines int,
) string {
	var output strings.Builder
	for line := 1; line <= lines; line++ {
		fmt.Fprintf(&output, wire.GeneratedOutputForm, line, line, lines)
	}
	return output.String()
}

func exitCodeOf(
	tool *toolcall.Tool,
	status string,
) any {
	switch {
	case tool.ExitCode != nil:
		return *tool.ExitCode
	case status == wire.StatusFailed:
		return wire.FailedExitCode
	case status == wire.StatusCompleted:
		return 0
	}
	return nil
}

func patchOf(
	tool *toolcall.Tool,
) string {
	switch {
	case tool.Patch != "":
		return tool.Patch
	case tool.PatchLines > 0:
		return generatedPatch(tool.Target, tool.PatchLines)
	case tool.EditBefore != "" || tool.EditAfter != "":
		return "-" + tool.EditBefore + "\n+" + tool.EditAfter + "\n"
	}
	return ""
}

func generatedPatch(
	path string,
	lines int,
) string {
	var patch strings.Builder
	fmt.Fprintf(&patch, wire.GeneratedPatchHead, path, lines)
	for line := 1; line <= lines; line++ {
		fmt.Fprintf(&patch, wire.GeneratedPatchLine, line, lines)
	}
	return patch.String()
}

func SettledStatus(
	status string,
) string {
	switch status {
	case wire.ScriptOpen, wire.ScriptInProgress, wire.ScriptPending, wire.ScriptAbandoned:
		return wire.StatusInProgress
	case wire.ScriptFail, wire.StatusFailed, wire.ScriptError, wire.StatusInterrupted:
		return wire.StatusFailed
	case wire.StatusDeclined:
		return wire.StatusDeclined
	}
	return wire.StatusCompleted
}
