package wire

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
)

const (
	EventSessionStart     = "SessionStart"
	EventSessionEnd       = "SessionEnd"
	EventUserPromptSubmit = "UserPromptSubmit"
	EventStop             = "Stop"
	EventStopFailure      = "StopFailure"
	EventPreCompact       = "PreCompact"
	EventPostCompact      = "PostCompact"
	EventMessageDisplay   = "MessageDisplay"
)

func (w Wire) SessionStart(
	source string,
	model string,
) payload.Payload {
	payload := w.Frame(EventSessionStart).With(payload.Payload{"source": source})
	if model != "" {
		payload["model"] = model
	}
	return payload
}

func (w Wire) SessionEnd(
	reason string,
) payload.Payload {
	return w.Frame(EventSessionEnd).With(payload.Payload{"reason": reason})
}

func (w Wire) UserPrompt(
	prompt string,
) payload.Payload {
	return w.ModeFrame(EventUserPromptSubmit).With(payload.Payload{"prompt": prompt})
}

func (w Wire) Stop(
	reply string,
	tasks []payload.Payload,
) payload.Payload {
	return w.TurnFrame(EventStop).With(payload.Payload{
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
) payload.Payload {
	payload := w.Frame(EventStopFailure).With(payload.Payload{"error": failure})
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
) payload.Payload {
	return w.Frame(EventPreCompact).With(payload.Payload{"trigger": trigger, "custom_instructions": nil})
}

func (w Wire) PostCompact(
	trigger string,
	summary string,
) payload.Payload {
	return w.Frame(EventPostCompact).With(payload.Payload{"trigger": trigger, "compact_summary": summary})
}

func (w Wire) MessageDelta(
	turnID string,
	messageID string,
	index int,
	delta string,
) payload.Payload {
	return w.messageFrame(turnID, messageID, index, delta).With(payload.Payload{"final": false})
}

func (w Wire) MessageEnd(
	turnID string,
	messageID string,
	index int,
	delta string,
) payload.Payload {
	return w.messageFrame(turnID, messageID, index, delta).With(payload.Payload{"final": true})
}

func (w Wire) messageFrame(
	turnID string,
	messageID string,
	index int,
	delta string,
) payload.Payload {
	return w.Frame(EventMessageDisplay).With(payload.Payload{
		"turn_id":    turnID,
		"message_id": messageID,
		"index":      index,
		"delta":      delta,
	})
}

func taskList(
	tasks []payload.Payload,
) (
	listed []any,
) {
	listed = make([]any, 0, len(tasks))
	for _, task := range tasks {
		listed = append(listed, task)
	}
	return listed
}
