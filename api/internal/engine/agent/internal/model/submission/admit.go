package submission

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Admit func(
	record record.Record,
	requestID string,
) (
	submission Submission,
	handled bool,
	err error,
)
