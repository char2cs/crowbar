package main

const (
	eventSubagentStart = "SubagentStart"
	eventSubagentStop  = "SubagentStop"
	eventTaskCreated   = "TaskCreated"
	eventTaskCompleted = "TaskCompleted"
)

func (w Wire) SubagentStart(
	scope Scope,
) Payload {
	return scope.Stamp(w.Frame(eventSubagentStart))
}

func (w Wire) SubagentStop(
	scope Scope,
	reply string,
	tasks []Payload,
) Payload {
	payload := scope.Stamp(w.TurnFrame(eventSubagentStop)).With(Payload{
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
	scope Scope,
	id string,
	subject string,
	description string,
) Payload {
	payload := scope.Stamp(w.Frame(event)).With(Payload{"task_id": id})
	if subject != "" {
		payload["task_subject"] = subject
	}
	if description != "" {
		payload["task_description"] = description
	}
	return payload
}
