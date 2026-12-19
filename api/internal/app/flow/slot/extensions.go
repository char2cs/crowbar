package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Extensions interface {
	Footers(
		ctx context.Context,
	) (
		[]extension.ID,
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
