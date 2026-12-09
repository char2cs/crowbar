package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Admit func(
	record thread.Record,
	requestID string,
) (
	submission model.AgentPromptSubmission,
	handled bool,
	err error,
)
