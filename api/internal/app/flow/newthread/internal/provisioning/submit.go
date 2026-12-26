package provisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type Submit interface {
	Run(
		ctx context.Context,
		in input.Submission,
	) (
		request.Outcome,
		error,
	)
}
