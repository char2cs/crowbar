package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Admit func(
	record thread.Record,
	requestID string,
) (
	submission domain.AgentPromptSubmission,
	handled bool,
	err error,
)
