package main

const (
	eventSessionStart     = "SessionStart"
	eventSessionEnd       = "SessionEnd"
	eventUserPromptSubmit = "UserPromptSubmit"
	eventStop             = "Stop"
	eventStopFailure      = "StopFailure"
	eventPreCompact       = "PreCompact"
	eventPostCompact      = "PostCompact"
	eventMessageDisplay   = "MessageDisplay"
)

func (w Wire) SessionStart(
	source string,
	model string,
) Payload {
	payload := w.Frame(eventSessionStart).With(Payload{"source": source})
	if model != "" {
		payload["model"] = model
	}
	return payload
}

func (w Wire) SessionEnd(
	reason string,
) Payload {
	return w.Frame(eventSessionEnd).With(Payload{"reason": reason})
}

func (w Wire) UserPrompt(
	prompt string,
) Payload {
	return w.ModeFrame(eventUserPromptSubmit).With(Payload{"prompt": prompt})
}

func (w Wire) Stop(
	reply string,
	tasks []Payload,
) Payload {
	return w.TurnFrame(eventStop).With(Payload{
		"stop_hook_active":       false,
		"last_assistant_message": reply,
		"background_tasks":       taskList(tasks),
		"session_crons":          []any{},
	})
}

func (w Wire) StopFailure(
	failure string,
	details string,
	reply string,
) Payload {
	payload := w.Frame(eventStopFailure).With(Payload{"error": failure})
	if details != "" {
		payload["error_details"] = details
	}
	if reply != "" {
		payload["last_assistant_message"] = reply
	}
	return payload
}

func (w Wire) PreCompact(
	trigger string,
) Payload {
	return w.Frame(eventPreCompact).With(Payload{"trigger": trigger, "custom_instructions": nil})
}

func (w Wire) PostCompact(
	trigger string,
	summary string,
) Payload {
	return w.Frame(eventPostCompact).With(Payload{"trigger": trigger, "compact_summary": summary})
}

func (w Wire) MessageDelta(
	turnID string,
	messageID string,
	index int,
	delta string,
) Payload {
	return w.messageFrame(turnID, messageID, index, delta).With(Payload{"final": false})
}

func (w Wire) MessageEnd(
	turnID string,
	messageID string,
	index int,
	delta string,
) Payload {
	return w.messageFrame(turnID, messageID, index, delta).With(Payload{"final": true})
}

func (w Wire) messageFrame(
	turnID string,
	messageID string,
	index int,
	delta string,
) Payload {
	return w.Frame(eventMessageDisplay).With(Payload{
		"turn_id":    turnID,
		"message_id": messageID,
		"index":      index,
		"delta":      delta,
	})
}

func taskList(
	tasks []Payload,
) (
	listed []any,
) {
	listed = make([]any, 0, len(tasks))
	for _, task := range tasks {
		listed = append(listed, task)
	}
	return listed
}
