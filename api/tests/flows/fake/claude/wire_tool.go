package main

const (
	eventPreToolUse         = "PreToolUse"
	eventPostToolUse        = "PostToolUse"
	eventPostToolUseFailure = "PostToolUseFailure"
	eventPermissionRequest  = "PermissionRequest"
	eventElicitation        = "Elicitation"
)

func (w Wire) PreTool(
	call ToolCall,
) Payload {
	return w.TurnFrame(eventPreToolUse).With(call.Fields())
}

func (w Wire) PostTool(
	call ToolCall,
	response any,
	durationMS int,
) Payload {
	return w.TurnFrame(eventPostToolUse).With(call.Fields()).With(Payload{
		"tool_response": response,
		"duration_ms":   durationMS,
	})
}

func (w Wire) ToolFailure(
	call ToolCall,
	failure string,
	durationMS int,
) Payload {
	return w.toolFailure(call, failure, durationMS).With(Payload{"is_interrupt": false})
}

func (w Wire) ToolInterruption(
	call ToolCall,
	failure string,
	durationMS int,
) Payload {
	return w.toolFailure(call, failure, durationMS).With(Payload{"is_interrupt": true})
}

func (w Wire) toolFailure(
	call ToolCall,
	failure string,
	durationMS int,
) Payload {
	return w.TurnFrame(eventPostToolUseFailure).With(call.Fields()).With(Payload{
		"error":       failure,
		"duration_ms": durationMS,
	})
}

func (w Wire) Permission(
	call ToolCall,
	suggestions []map[string]any,
) Payload {
	payload := w.ModeFrame(eventPermissionRequest).With(call.Fields())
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
) Payload {
	return w.Frame(eventElicitation).With(Payload{
		"message":          message,
		"mcp_server_name":  server,
		"mode":             mode,
		"requested_schema": schema,
	})
}
