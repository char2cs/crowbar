package reprovisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type Roster interface {
	Of(
		ctx context.Context,
		space string,
		folder string,
	) (
		request.Contributors,
		error,
	)
}
