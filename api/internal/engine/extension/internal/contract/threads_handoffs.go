package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ThreadsHandoffs interface {
	Names(
		ctx context.Context,
		owner domain.ExtensionID,
		thread domain.ThreadID,
	) bool
}
