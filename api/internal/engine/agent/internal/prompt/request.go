package prompt

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
		return "", fmt.Errorf("prompt: send: text is required: %w", problem.ErrInvalidArgument)
	}
	if len([]byte(text)) > maxPromptBytes {
		return "", fmt.Errorf("prompt: send: text exceeds %d bytes: %w", maxPromptBytes, problem.ErrInvalidArgument)
	}
	if strings.IndexByte(text, 0) >= 0 {
		return "", fmt.Errorf("prompt: send: text contains an unsupported NUL byte: %w", problem.ErrInvalidArgument)
	}
	parsed, err := uuid.Parse(clientRequestID)
	if err != nil {
		return "", fmt.Errorf("prompt: send: clientRequestId must be a UUID: %w", problem.ErrInvalidArgument)
	}
	return parsed.String(), nil
}
