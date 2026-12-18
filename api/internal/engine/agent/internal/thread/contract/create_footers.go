package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Footers interface {
	DeclaresFooter(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		bool,
		error,
	)
}
