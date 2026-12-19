package fact

import (
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Subject struct {
	Space  string
	Folder string
	Thread thread.ID
}

func SubjectOf(
	op domainoperation.Operation,
) Subject {
	return Subject{Space: op.Space, Folder: op.Folder, Thread: op.Thread}
}
