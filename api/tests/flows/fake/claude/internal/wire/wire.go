package wire

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
)

const (
	KeySessionID      = "session_id"
	KeyTranscriptPath = "transcript_path"
	KeyCwd            = "cwd"
	KeyPromptID       = "prompt_id"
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
	frame payload.Payload,
) {
	frame = payload.Payload{
		KeySessionID:      w.SessionID,
		KeyTranscriptPath: w.TranscriptPath,
		KeyCwd:            w.Cwd,
		keyEventName:      event,
	}
	if w.PromptID != "" {
		frame[KeyPromptID] = w.PromptID
	}
	return frame
}

func (w Wire) ModeFrame(
	event string,
) payload.Payload {
	return w.Frame(event).With(payload.Payload{keyPermissionMode: w.PermissionMode})
}

func (w Wire) TurnFrame(
	event string,
) payload.Payload {
	return w.ModeFrame(event).With(payload.Payload{keyEffort: payload.Payload{keyLevel: w.Effort}})
}
