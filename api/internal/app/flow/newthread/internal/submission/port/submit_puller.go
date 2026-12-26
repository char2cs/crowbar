package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type SubmitPuller interface {
	Entry(
		ctx context.Context,
		in input.Retrieval,
	) (
		request.Footer,
		error,
	)
}
