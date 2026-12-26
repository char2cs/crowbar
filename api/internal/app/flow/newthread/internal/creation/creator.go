package creation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Creator interface {
	Create(
		ctx context.Context,
		req request.Request,
	) (
		agent.Thread,
		error,
	)
}
