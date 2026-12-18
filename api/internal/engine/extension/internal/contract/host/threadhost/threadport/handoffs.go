package threadport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Handoffs interface {
	Names(
		ctx context.Context,
		owner domain.ExtensionID,
		thread domain.ThreadID,
	) bool
}
