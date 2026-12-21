package choicemap

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	maxChoiceOptions     = 32
	maxChoiceSchemaBytes = 8 << 10
	reasonPlaceholder    = "{reason_json}"
)

func declaresChoice(fields descriptor.FieldMap) bool {
	choiceFields := []string{
		"prompt_id", "tool_name", "tool_input", "questions", "suggestions", "suggestion_type",
	}
	for _, name := range choiceFields {
		if len(fields[name]) > 0 {
			return true
		}
	}
	return false
}

func MarkReasons(
	options []choice.Option,
	d *descriptor.Descriptor,
	canonical string,
) {
	answer, ok := d.AnswerFor(canonical)
	if !ok {
		return
	}
	for i := range options {
		options[i].Reason = strings.Contains(answer.Responses[options[i].ID], reasonPlaceholder)
	}
}

func PermissionChoice(source payload.Payload[descriptor.Expr]) *choice.Prompt {
	if !declaresChoice(source.Fields) {
		return nil
	}
	prompt := toolChoice(source)
	prompt.ToolTarget = source.Get("tool_target")
	prompt.ToolInput = source.JSON(source.Fields["tool_input"])
	prompt.MCPServer = source.Get("mcp_server")
	return prompt
}

func toolChoice(source payload.Payload[descriptor.Expr]) *choice.Prompt {
	promptID := source.Get("prompt_id")
	toolName := source.Get("tool_name")
	questions := source.Objects(source.Fields["questions"])
	if len(questions) > 0 {
		return questionChoice(source, questions, promptID, toolName)
	}
	return &choice.Prompt{
		Kind:     choice.KindToolPermission,
		PromptID: promptID,
		ToolName: toolName,
		Title:    toolName,
		Options: []choice.Option{
			{ID: choice.OptionAllow, Kind: choice.OptionAllow, Label: "Allow"},
			{ID: choice.OptionDeny, Kind: choice.OptionDeny, Label: "Deny"},
		},
	}
}

func ElicitationChoice(
	source payload.Payload[descriptor.Expr],
	message string,
) *choice.Prompt {
	return &choice.Prompt{
		Kind:      choice.KindElicitation,
		Title:     source.Get("mcp_server"),
		MCPServer: source.Get("mcp_server"),
		Question:  message,
		Mode:      source.Get("mode"),
		Schema:    boundedSchema(source, source.Fields["schema"]),
	}
}

func boundedSchema(
	source payload.Payload[descriptor.Expr],
	paths descriptor.Expr,
) []byte {
	data := source.JSON(paths)
	if len(data) > maxChoiceSchemaBytes {
		return nil
	}
	return data
}
