package extui

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Holds interface {
	Hold(
		ctx context.Context,
		req operation.HoldRequest,
	) error
}
