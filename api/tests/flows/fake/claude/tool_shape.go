package main

import (
	"fmt"
	"maps"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

const (
	kindEdit          = "edit"
	kindExecute       = "execute"
	nameMonitor       = "Monitor"
	taskTypeMonitor   = "monitor"
	taskTypeSubagent  = "subagent"
	defaultOutputName = "ok"
	mcpNamePrefix     = "mcp__"
	mcpNameJoiner     = "__"
	statusOpen        = "open"
	statusFail        = "fail"
	statusInterrupted = "interrupted"
)

func toolTargetKeys() map[string]string {
	return map[string]string{
		"read":    "file_path",
		kindEdit:  "file_path",
		"execute": "command",
		"search":  "pattern",
		"fetch":   "url",
	}
}

func toolName(
	action toolcall.Tool,
) string {
	if action.MCPServer == "" {
		return action.Name
	}
	tool := action.MCPTool
	if tool == "" {
		tool = action.Name
	}
	return mcpNamePrefix + action.MCPServer + mcpNameJoiner + tool
}

func toolInput(
	action toolcall.Tool,
) (
	input Payload,
) {
	input = Payload{}
	maps.Copy(input, action.Input)
	setMissing(input, toolTargetKeys()[action.Kind], action.Target)
	setMissing(input, "description", action.Title)
	setMissing(input, "old_string", action.EditBefore)
	setMissing(input, editAfterKey(action), action.EditAfter)
	setMissing(input, "task_id", action.StopsShell)
	return input
}

func editAfterKey(
	action toolcall.Tool,
) string {
	if action.EditBefore == "" {
		return "content"
	}
	return "new_string"
}

func setMissing(
	input Payload,
	key string,
	value string,
) {
	if key == "" || value == "" {
		return
	}
	if _, present := input[key]; !present {
		input[key] = value
	}
}

func toolOutput(
	action toolcall.Tool,
) string {
	if action.Output != "" || action.OutputLines <= 0 {
		return action.Output
	}
	var output strings.Builder
	for line := 1; line <= action.OutputLines; line++ {
		fmt.Fprintf(&output, "[%05d] build step %d of %d: ok\n", line, line, action.OutputLines)
	}
	return output.String()
}

func toolPatch(
	action toolcall.Tool,
) []Payload {
	text := action.Patch
	if text == "" && action.PatchLines > 0 {
		text = generatedPatch(action)
	}
	if text == "" {
		return nil
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	return []Payload{{"oldStart": 0, "oldLines": 0, "newStart": 1, "newLines": len(lines), "lines": lines}}
}

func generatedPatch(
	action toolcall.Tool,
) string {
	var patch strings.Builder
	for line := 1; line <= action.PatchLines; line++ {
		fmt.Fprintf(&patch, "+generated line %d of %d\n", line, action.PatchLines)
	}
	return patch.String()
}

func toolResponse(
	action toolcall.Tool,
	output string,
) any {
	switch {
	case action.SpawnsScope != "":
		return Payload{"agentId": action.SpawnsScope, "status": "async_launched"}
	case action.Kind == kindExecute || output != "" || action.SpawnsShell != "" || action.StopsShell != "":
		return shellResponse(action, output)
	case action.Patch != "" || action.PatchLines > 0:
		return Payload{"filePath": action.Target, "structuredPatch": toolPatch(action)}
	}
	if action.Result == "" {
		return defaultOutputName
	}
	return action.Result
}

func shellResponse(
	action toolcall.Tool,
	output string,
) (
	response Payload,
) {
	response = Payload{
		"stdout": output, "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": output == "",
	}
	switch {
	case action.SpawnsShell != "" && action.Name == nameMonitor:
		response["taskId"] = action.SpawnsShell
	case action.SpawnsShell != "":
		response["backgroundTaskId"] = action.SpawnsShell
	case action.StopsShell != "":
		response["task_id"] = action.StopsShell
	}
	return response
}
