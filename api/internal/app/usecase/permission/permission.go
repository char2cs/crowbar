package permission

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrClientRequired = problem.New(problem.InvalidArgument, "approving client is required")

func New(
	grants Grants,
	records Records,
	clock Clock,
) Approvals {
	return &usecase{grants: grants, records: records, clock: clock}
}
