package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Extensions interface {
	Footers(
		ctx context.Context,
	) (
		[]domain.ExtensionID,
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
