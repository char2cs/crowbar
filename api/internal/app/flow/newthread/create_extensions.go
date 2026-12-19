package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CreateExtensions interface {
	DeclaresFooter(
		ctx context.Context,
		extension extension.ID,
	) (
		bool,
		error,
	)
	DeclaresSubmit(
		ctx context.Context,
		extension extension.ID,
		submit string,
	) (
		bool,
		error,
	)
}
