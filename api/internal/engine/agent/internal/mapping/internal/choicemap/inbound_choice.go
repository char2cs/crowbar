package choicemap

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/hookdoc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"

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

func MarkReasons(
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

func PermissionChoice(payload hookdoc.InboundHookPayload) *model.ChoicePrompt {
	if !declaresChoice(payload.Fields) {
		return nil
	}
	prompt := toolChoice(payload)
	prompt.ToolTarget = payload.Get("tool_target")
	prompt.ToolInput = mapvalue.JSON(payload.Decoded, payload.Fields["tool_input"])
	prompt.MCPServer = payload.Get("mcp_server")
	return prompt
}

func toolChoice(payload hookdoc.InboundHookPayload) *model.ChoicePrompt {
	promptID := payload.Get("prompt_id")
	toolName := payload.Get("tool_name")
	questions := mapvalue.Objects(payload.Decoded, payload.Fields["questions"])
	if len(questions) > 0 {
		return questionChoice(payload.Fields, questions, promptID, toolName)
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

func ElicitationChoice(
	payload hookdoc.InboundHookPayload,
	message string,
) *model.ChoicePrompt {
	return &model.ChoicePrompt{
		Kind:      model.ChoiceElicitation,
		Title:     payload.Get("mcp_server"),
		MCPServer: payload.Get("mcp_server"),
		Question:  message,
		Mode:      payload.Get("mode"),
		Schema:    boundedSchema(payload.Decoded, payload.Fields["schema"]),
	}
}

func boundedSchema(
	decoded map[string]any,
	paths descriptor.Expr,
) []byte {
	data := mapvalue.JSON(decoded, paths)
	if len(data) > maxChoiceSchemaBytes {
		return nil
	}
	return data
}
