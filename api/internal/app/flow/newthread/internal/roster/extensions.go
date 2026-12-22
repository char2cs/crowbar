package roster

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Extensions interface {
	DeclaresFooter(
		ctx context.Context,
		extension extension.ID,
	) (
		bool,
		error,
	)
	Footers(
		ctx context.Context,
	) (
		[]extension.ID,
		error,
	)
}
