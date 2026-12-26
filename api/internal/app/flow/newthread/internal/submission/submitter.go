package submission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type Submitter interface {
	Run(
		ctx context.Context,
		in input.Submission,
	) (
		outcome request.Outcome,
		err error,
	)
}
