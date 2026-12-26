package creation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type Submitter interface {
	Submit(
		ctx context.Context,
		req newthread.CreateRequest,
	) error
}
