package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
)

type Runners interface {
	Verify(
		ctx context.Context,
		token string,
		server string,
	) (
		caller.Verified,
		error,
	)
	VerifyRelay(
		ctx context.Context,
		token string,
		server string,
	) (
		caller.Verified,
		error,
	)
}
