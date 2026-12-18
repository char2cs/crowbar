package wire

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
)

const (
	EventSubagentStart = "SubagentStart"
	EventSubagentStop  = "SubagentStop"
	EventTaskCreated   = "TaskCreated"
	EventTaskCompleted = "TaskCompleted"
)

func (w Wire) SubagentStart(
	scope payload.Scope,
) payload.Payload {
	return scope.Stamp(w.Frame(EventSubagentStart))
}

func (w Wire) SubagentStop(
	scope payload.Scope,
	reply string,
	tasks []payload.Payload,
) payload.Payload {
	payload := scope.Stamp(w.TurnFrame(EventSubagentStop)).With(payload.Payload{
		"stop_hook_active":      false,
		"agent_transcript_path": w.TranscriptPath,
		"background_tasks":      taskList(tasks),
		"session_crons":         []any{},
	})
	if reply != "" {
		payload["last_assistant_message"] = reply
	}
	return payload
}

func (w Wire) Task(
	event string,
	scope payload.Scope,
	id string,
	subject string,
	description string,
) payload.Payload {
	payload := scope.Stamp(w.Frame(event)).With(payload.Payload{"task_id": id})
	if subject != "" {
		payload["task_subject"] = subject
	}
	if description != "" {
		payload["task_description"] = description
	}
	return payload
}
