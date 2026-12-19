package extui

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type Holds interface {
	Hold(
		ctx context.Context,
		req call.HoldRequest,
	) error
}
