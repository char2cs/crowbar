package codex

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func toolItem(
	tool *script.Tool,
	id string,
	status string,
) map[string]any {
	switch {
	case tool.Kind == kindMCP || tool.MCPServer != "":
		return mcpItem(tool, id, status)
	case tool.Kind == kindEdit:
		return fileChangeItem(tool, id, status)
	case tool.Kind == kindFetch:
		return map[string]any{"type": itemWebSearch, "id": id, "query": cmp.Or(tool.Target, tool.Name)}
	case tool.Kind == kindSubagent || tool.Kind == kindMeta:
		return collabItem(tool, id, status)
	}
	return commandItem(tool, id, status)
}

func commandItem(
	tool *script.Tool,
	id string,
	status string,
) (
	item map[string]any,
) {
	command := cmp.Or(tool.Target, tool.Name)
	item = map[string]any{
		"type":             itemCommand,
		"id":               id,
		"command":          command,
		"status":           status,
		"processId":        nilIfEmpty(cmp.Or(tool.ShellRef, tool.SpawnsShell)),
		"commandActions":   []any{map[string]any{"type": actionOf(tool.Kind), "command": command}},
		"aggregatedOutput": nil,
		"exitCode":         nil,
		"durationMs":       nil,
	}
	if status != statusInProgress {
		item["aggregatedOutput"] = outputOf(tool)
		item["exitCode"] = exitCodeOf(tool, status)
		item["durationMs"] = tool.MS
	}
	return item
}

func fileChangeItem(
	tool *script.Tool,
	id string,
	status string,
) map[string]any {
	change := map[string]any{
		"path": tool.Target,
		"kind": map[string]any{"type": changeUpdate},
		"diff": patchOf(tool),
	}
	return map[string]any{"type": itemFileChange, "id": id, "changes": []any{change}, "status": status}
}

func mcpItem(
	tool *script.Tool,
	id string,
	status string,
) (
	item map[string]any,
) {
	item = map[string]any{
		"type":       itemMCPToolCall,
		"id":         id,
		"server":     tool.MCPServer,
		"tool":       cmp.Or(tool.MCPTool, tool.Name),
		"status":     status,
		"arguments":  tool.Input,
		"result":     nil,
		"error":      nil,
		"durationMs": nil,
	}
	if status == statusCompleted {
		item["result"] = map[string]any{
			"content":           []any{map[string]any{"type": contentText, "text": tool.Result}},
			"structuredContent": nil,
		}
	}
	if status == statusFailed {
		item["error"] = map[string]any{"message": cmp.Or(tool.Error, status)}
	}
	if status != statusInProgress {
		item["durationMs"] = tool.MS
	}
	return item
}

func collabItem(
	tool *script.Tool,
	id string,
	status string,
) map[string]any {
	name, receiver := collabSpawn, tool.SpawnsScope
	if tool.Kind == kindMeta {
		name, receiver = collabWait, tool.AddressesScope
	}
	receivers := []any{}
	spawned := status != statusInProgress
	addressed := tool.Kind == kindMeta
	listed := spawned || addressed
	if receiver != "" && listed {
		receivers = append(receivers, receiver)
	}
	return map[string]any{
		"type":              itemCollabAgent,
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
	if status == statusDeclined {
		return statusFailed
	}
	return status
}

func actionOf(
	kind string,
) string {
	switch kind {
	case kindRead:
		return actionRead
	case kindSearch:
		return actionSearch
	}
	return actionUnknown
}

func outputOf(
	tool *script.Tool,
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
		fmt.Fprintf(&output, generatedOutputForm, line, line, lines)
	}
	return output.String()
}

func exitCodeOf(
	tool *script.Tool,
	status string,
) any {
	switch {
	case tool.ExitCode != nil:
		return *tool.ExitCode
	case status == statusFailed:
		return failedExitCode
	case status == statusCompleted:
		return 0
	}
	return nil
}

func patchOf(
	tool *script.Tool,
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
	fmt.Fprintf(&patch, generatedPatchHead, path, lines)
	for line := 1; line <= lines; line++ {
		fmt.Fprintf(&patch, generatedPatchLine, line, lines)
	}
	return patch.String()
}

func settledStatus(
	status string,
) string {
	switch status {
	case scriptOpen, scriptInProgress, scriptPending, scriptAbandoned:
		return statusInProgress
	case scriptFail, statusFailed, scriptError, statusInterrupted:
		return statusFailed
	case statusDeclined:
		return statusDeclined
	}
	return statusCompleted
}
