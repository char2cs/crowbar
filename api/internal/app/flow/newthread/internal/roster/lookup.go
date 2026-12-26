package roster

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type Lookup interface {
	Of(
		ctx context.Context,
		space string,
		folder string,
	) (
		contributors request.Contributors,
		err error,
	)
}
