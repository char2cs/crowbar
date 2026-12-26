package provisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

type Provisioner interface {
	Run(
		ctx context.Context,
		req request.Request,
	) error
}
