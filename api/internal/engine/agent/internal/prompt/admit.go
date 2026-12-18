package prompt

import (
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Admit func(
	record thread.Record,
	requestID string,
) (
	submission modelsubmission.Submission,
	handled bool,
	err error,
)
