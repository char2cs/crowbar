package env

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Footer interface {
	DeclaresFooter(
		ctx context.Context,
		extension extension.ID,
	) (
		bool,
		error,
	)
}
