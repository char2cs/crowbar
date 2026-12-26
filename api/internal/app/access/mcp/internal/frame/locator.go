package frame

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
)

type Locator interface {
	Locate(
		ctx context.Context,
		verified caller.Verified,
	) (
		found Location,
		err error,
	)
}
