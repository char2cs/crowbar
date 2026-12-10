package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CreateExtensions interface {
	DeclaresFooter(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		bool,
		error,
	)
	DeclaresSubmit(
		ctx context.Context,
		extension domain.ExtensionID,
		submit string,
	) (
		bool,
		error,
	)
}
