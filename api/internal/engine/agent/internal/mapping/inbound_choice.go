package mapping

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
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
	options []model.ChoiceOption,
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

func permissionChoice(payload inboundHookPayload) *model.ChoicePrompt {
	if !declaresChoice(payload.fields) {
		return nil
	}
	prompt := toolChoice(payload)
	prompt.ToolTarget = payload.get("tool_target")
	prompt.ToolInput = JSON(payload.decoded, payload.fields["tool_input"])
	prompt.MCPServer = payload.get("mcp_server")
	return prompt
}

func toolChoice(payload inboundHookPayload) *model.ChoicePrompt {
	promptID := payload.get("prompt_id")
	toolName := payload.get("tool_name")
	questions := Objects(payload.decoded, payload.fields["questions"])
	if len(questions) > 0 {
		return questionChoice(payload.fields, questions, promptID, toolName)
	}
	return &model.ChoicePrompt{
		Kind:     model.ChoiceToolPermission,
		PromptID: promptID,
		ToolName: toolName,
		Title:    toolName,
		Options: []model.ChoiceOption{
			{ID: model.ChoiceOptionAllow, Kind: model.ChoiceOptionAllow, Label: "Allow"},
			{ID: model.ChoiceOptionDeny, Kind: model.ChoiceOptionDeny, Label: "Deny"},
		},
	}
}

func elicitationChoice(
	payload inboundHookPayload,
	message string,
) *model.ChoicePrompt {
	return &model.ChoicePrompt{
		Kind:      model.ChoiceElicitation,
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
