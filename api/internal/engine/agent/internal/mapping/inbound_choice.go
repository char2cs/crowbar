package mapping

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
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

func markReasons(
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

func permissionChoice(payload inboundHookPayload) *choice.Prompt {
	if !declaresChoice(payload.fields) {
		return nil
	}
	prompt := toolChoice(payload)
	prompt.ToolTarget = payload.get("tool_target")
	prompt.ToolInput = JSON(payload.decoded, payload.fields["tool_input"])
	prompt.MCPServer = payload.get("mcp_server")
	return prompt
}

func toolChoice(payload inboundHookPayload) *choice.Prompt {
	promptID := payload.get("prompt_id")
	toolName := payload.get("tool_name")
	questions := Objects(payload.decoded, payload.fields["questions"])
	if len(questions) > 0 {
		return questionChoice(payload.fields, questions, promptID, toolName)
	}
	return &choice.Prompt{
		Kind:     choice.ToolPermission,
		PromptID: promptID,
		ToolName: toolName,
		Title:    toolName,
		Options: []choice.Option{
			{ID: choice.OptionAllow, Kind: choice.OptionAllow, Label: "Allow"},
			{ID: choice.OptionDeny, Kind: choice.OptionDeny, Label: "Deny"},
		},
	}
}

func elicitationChoice(
	payload inboundHookPayload,
	message string,
) *choice.Prompt {
	return &choice.Prompt{
		Kind:      choice.Elicitation,
		Title:     payload.get("mcp_server"),
		MCPServer: payload.get("mcp_server"),
		Question:  message,
		Mode:      payload.get("mode"),
		Schema:    boundedSchema(payload.decoded, payload.fields["schema"]),
	}
}

func boundedSchema(
	decoded map[string]any,
	paths descriptor.Expr,
) []byte {
	data := JSON(decoded, paths)
	if len(data) > maxChoiceSchemaBytes {
		return nil
	}
	return data
}
