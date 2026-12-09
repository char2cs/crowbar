package prompt

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

const maxPromptBytes = 64 * 1024

type request struct {
	record thread.Record
	id     string
	text   string
	live   model.Runner
	target Target
}

func normaliseRequest(
	text string,
	clientRequestID string,
) (
	string,
	error,
) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("prompt: send: text is required: %w", model.ErrProblemInvalidArgument)
	}
	if len([]byte(text)) > maxPromptBytes {
		return "", fmt.Errorf("prompt: send: text exceeds %d bytes: %w", maxPromptBytes, model.ErrProblemInvalidArgument)
	}
	if strings.IndexByte(text, 0) >= 0 {
		return "", fmt.Errorf("prompt: send: text contains an unsupported NUL byte: %w", model.ErrProblemInvalidArgument)
	}
	parsed, err := uuid.Parse(clientRequestID)
	if err != nil {
		return "", fmt.Errorf("prompt: send: clientRequestId must be a UUID: %w", model.ErrProblemInvalidArgument)
	}
	return parsed.String(), nil
}
