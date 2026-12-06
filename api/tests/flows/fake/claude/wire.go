package main

const (
	keySessionID      = "session_id"
	keyTranscriptPath = "transcript_path"
	keyCwd            = "cwd"
	keyPromptID       = "prompt_id"
	keyEventName      = "hook_event_name"
	keyPermissionMode = "permission_mode"
	keyEffort         = "effort"
	keyLevel          = "level"
)

type Wire struct {
	SessionID      string
	TranscriptPath string
	Cwd            string
	PromptID       string
	PermissionMode string
	Effort         string
}

func (w Wire) Frame(
	event string,
) (
	frame Payload,
) {
	frame = Payload{
		keySessionID:      w.SessionID,
		keyTranscriptPath: w.TranscriptPath,
		keyCwd:            w.Cwd,
		keyEventName:      event,
	}
	if w.PromptID != "" {
		frame[keyPromptID] = w.PromptID
	}
	return frame
}

func (w Wire) ModeFrame(
	event string,
) Payload {
	return w.Frame(event).With(Payload{keyPermissionMode: w.PermissionMode})
}

func (w Wire) TurnFrame(
	event string,
) Payload {
	return w.ModeFrame(event).With(Payload{keyEffort: Payload{keyLevel: w.Effort}})
}
