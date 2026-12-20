package payload

import (
	"fmt"
	"maps"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

const (
	KindEdit          = "edit"
	KindExecute       = "execute"
	NameMonitor       = "Monitor"
	TaskTypeMonitor   = "monitor"
	TaskTypeSubagent  = "subagent"
	defaultOutputName = "ok"
	McpNamePrefix     = "mcp__"
	McpNameJoiner     = "__"
	StatusOpen        = "open"
	StatusFail        = "fail"
	StatusInterrupted = "interrupted"
)

func ToolTargetKeys() map[string]string {
	return map[string]string{
		"read":    "file_path",
		KindEdit:  "file_path",
		"execute": "command",
		"search":  "pattern",
		"fetch":   "url",
	}
}

func ToolName(
	action toolcall.Tool,
) string {
	if action.MCPServer == "" {
		return action.Name
	}
	tool := action.MCPTool
	if tool == "" {
		tool = action.Name
	}
	return McpNamePrefix + action.MCPServer + McpNameJoiner + tool
}

func ToolInput(
	action toolcall.Tool,
) (
	input Payload,
) {
	input = Payload{}
	maps.Copy(input, action.Input)
	SetMissing(input, ToolTargetKeys()[action.Kind], action.Target)
	SetMissing(input, "description", action.Title)
	SetMissing(input, "old_string", action.EditBefore)
	SetMissing(input, editAfterKey(action), action.EditAfter)
	SetMissing(input, "task_id", action.StopsShell)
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

func SetMissing(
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

func ToolOutput(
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

func ToolResponse(
	action toolcall.Tool,
	output string,
) any {
	switch {
	case action.SpawnsScope != "":
		return Payload{"agentId": action.SpawnsScope, "status": "async_launched"}
	case action.Kind == KindExecute || output != "" || action.SpawnsShell != "" || action.StopsShell != "":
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
	case action.SpawnsShell != "" && action.Name == NameMonitor:
		response["taskId"] = action.SpawnsShell
	case action.SpawnsShell != "":
		response["backgroundTaskId"] = action.SpawnsShell
	case action.StopsShell != "":
		response["task_id"] = action.StopsShell
	}
	return response
}

const identityWidth = 16

func Identify(
	prefix string,
) string {
	return prefix + uuid.NewString()[:identityWidth]
}
