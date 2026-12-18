package prompt

import (
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Admit func(
	record threadrecord.Record,
	requestID string,
) (
	submission modelsubmission.Submission,
	handled bool,
	err error,
)
