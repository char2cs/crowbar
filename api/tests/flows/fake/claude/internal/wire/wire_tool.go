package wire

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
)

const (
	EventPreToolUse         = "PreToolUse"
	EventPostToolUse        = "PostToolUse"
	EventPostToolUseFailure = "PostToolUseFailure"
	EventPermissionRequest  = "PermissionRequest"
	EventElicitation        = "Elicitation"
)

func (w Wire) PreTool(
	call payload.ToolCall,
) payload.Payload {
	return w.TurnFrame(EventPreToolUse).With(call.Fields())
}

func (w Wire) PostTool(
	call payload.ToolCall,
	response any,
	durationMS int,
) payload.Payload {
	return w.TurnFrame(EventPostToolUse).With(call.Fields()).With(payload.Payload{
		"tool_response": response,
		"duration_ms":   durationMS,
	})
}

func (w Wire) ToolFailure(
	call payload.ToolCall,
	failure string,
	durationMS int,
) payload.Payload {
	return w.toolFailure(call, failure, durationMS).With(payload.Payload{"is_interrupt": false})
}

func (w Wire) ToolInterruption(
	call payload.ToolCall,
	failure string,
	durationMS int,
) payload.Payload {
	return w.toolFailure(call, failure, durationMS).With(payload.Payload{"is_interrupt": true})
}

func (w Wire) toolFailure(
	call payload.ToolCall,
	failure string,
	durationMS int,
) payload.Payload {
	return w.TurnFrame(EventPostToolUseFailure).With(call.Fields()).With(payload.Payload{
		"error":       failure,
		"duration_ms": durationMS,
	})
}

func (w Wire) Permission(
	call payload.ToolCall,
	suggestions []map[string]any,
) payload.Payload {
	payload := w.ModeFrame(EventPermissionRequest).With(call.Fields())
	if len(suggestions) > 0 {
		payload["permission_suggestions"] = suggestions
	}
	return payload
}

func (w Wire) Elicitation(
	message string,
	server string,
	mode string,
	schema map[string]any,
) payload.Payload {
	return w.Frame(EventElicitation).With(payload.Payload{
		"message":          message,
		"mcp_server_name":  server,
		"mode":             mode,
		"requested_schema": schema,
	})
}
