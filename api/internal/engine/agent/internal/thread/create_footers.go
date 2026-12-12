package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CreateFooters interface {
	DeclaresFooter(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		bool,
		error,
	)
}
