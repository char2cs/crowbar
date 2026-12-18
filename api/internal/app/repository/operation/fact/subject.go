package fact

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Subject struct {
	Space  string
	Folder string
	Thread domain.ThreadID
}

func SubjectOf(
	op domainoperation.Operation,
) Subject {
	return Subject{Space: op.Space, Folder: op.Folder, Thread: op.Thread}
}
