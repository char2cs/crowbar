package retrieval

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type Puller interface {
	Entry(
		ctx context.Context,
		in input.Retrieval,
	) (
		entry request.Footer,
		err error,
	)
}
