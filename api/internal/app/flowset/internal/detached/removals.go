package detached

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type Removals interface {
	Run(
		ctx context.Context,
	) error
	Resume(
		ctx context.Context,
	) error
	Hold(
		ctx context.Context,
		req call.HoldRequest,
	) error
}
