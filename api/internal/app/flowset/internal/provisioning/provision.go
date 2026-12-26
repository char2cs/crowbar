package provisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type Provision interface {
	Submit(
		ctx context.Context,
		req newthread.CreateRequest,
	) error
}
