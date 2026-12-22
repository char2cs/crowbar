package relay

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
)

type Access interface {
	Relay(
		ctx context.Context,
		req mcpview.Request,
	) (
		mcpview.Response,
		error,
	)
}
