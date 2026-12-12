package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type FooterDeclarer interface {
	DeclaresFooter(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		bool,
		error,
	)
}
